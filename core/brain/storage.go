package brain

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"

	_ "modernc.org/sqlite"
)

// ErrNaoEncontrado é devolvido quando o registro não existe.
var ErrNaoEncontrado = errors.New("não encontrado")

// ArmazenamentoLocal implementa IStorage usando SQLite.
//
// Com uma Cifra configurada, segredos (chaves de API) e o histórico
// (títulos e mensagens) são gravados cifrados com AES-256-GCM.
type ArmazenamentoLocal struct {
	db    *sql.DB
	cifra *seguranca.Cifra
}

// Opcao configura o armazenamento.
type Opcao func(*ArmazenamentoLocal)

// ComCifra liga a criptografia em repouso.
func ComCifra(c *seguranca.Cifra) Opcao {
	return func(a *ArmazenamentoLocal) { a.cifra = c }
}

// NovoArmazenamentoLocal cria uma instância de storage com o caminho do banco.
// Use ":memory:" para testes ou um caminho de arquivo para persistência.
func NovoArmazenamentoLocal(caminho string, opcoes ...Opcao) (*ArmazenamentoLocal, error) {
	dsn := caminho
	if caminho != ":memory:" {
		if dir := filepath.Dir(caminho); dir != "" {
			_ = os.MkdirAll(dir, 0o700)
		}
		// Cria o arquivo com permissão restrita antes do SQLite abrir.
		if f, err := os.OpenFile(caminho, os.O_CREATE|os.O_RDWR, 0o600); err == nil { // #nosec G304 -- caminho do banco vem da configuração local
			_ = f.Close()
		}
		dsn = "file:" + caminho + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=secure_delete(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir sqlite: %w", err)
	}
	if caminho == ":memory:" {
		// Cada conexão de :memory: é um banco diferente; usamos só uma.
		db.SetMaxOpenConns(1)
		if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
			return nil, err
		}
	}
	a := &ArmazenamentoLocal{db: db}
	for _, o := range opcoes {
		o(a)
	}
	if err := a.Inicializa(); err != nil {
		return nil, err
	}
	return a, nil
}

// Fecha fecha o banco.
func (a *ArmazenamentoLocal) Fecha() error { return a.db.Close() }

// DB expõe o banco para pacotes irmãos (presets, votos).
func (a *ArmazenamentoLocal) DB() *sql.DB { return a.db }

// Inicializa cria as tabelas e aplica migrações.
func (a *ArmazenamentoLocal) Inicializa() error {
	if err := aplicaMigracoes(a.db); err != nil {
		return err
	}
	if err := a.migraSegredosEmTextoPuro(); err != nil {
		return err
	}
	return a.migraHistoricoEmTextoPuro()
}

// migraHistoricoEmTextoPuro cifra títulos e mensagens antigos que estão em
// texto puro (bancos de antes da criptografia), se a cifra do histórico
// estiver ligada. Roda numa transação; secure_delete apaga as páginas antigas.
func (a *ArmazenamentoLocal) migraHistoricoEmTextoPuro() error {
	if a.cifra == nil || !a.historicoCifrado() {
		return nil
	}
	type linha struct {
		id    any
		valor string
	}
	coleta := func(consulta string) ([]linha, error) {
		rows, err := a.db.Query(consulta)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var out []linha
		for rows.Next() {
			var l linha
			if err := rows.Scan(&l.id, &l.valor); err != nil {
				return nil, err
			}
			if l.valor != "" && !seguranca.EstaCifrado(l.valor) {
				out = append(out, l)
			}
		}
		return out, rows.Err()
	}
	titulos, err := coleta(`SELECT id, titulo FROM conversas`)
	if err != nil {
		return err
	}
	msgs, err := coleta(`SELECT id, conteudo FROM mensagens`)
	if err != nil {
		return err
	}
	if len(titulos) == 0 && len(msgs) == 0 {
		return nil
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	for _, grupo := range []struct {
		sql    string
		linhas []linha
	}{
		{`UPDATE conversas SET titulo = ? WHERE id = ?`, titulos},
		{`UPDATE mensagens SET conteudo = ? WHERE id = ?`, msgs},
	} {
		for _, l := range grupo.linhas {
			c, err := a.cifrar(l.valor)
			if err != nil {
				_ = tx.Rollback()
				return err
			}
			if _, err := tx.Exec(grupo.sql, c, l.id); err != nil {
				_ = tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit()
}

// --- cifra auxiliar ---------------------------------------------------------

func (a *ArmazenamentoLocal) cifrar(v string) (string, error) {
	if a.cifra == nil || v == "" {
		return v, nil
	}
	return a.cifra.Cifrar(v)
}

func (a *ArmazenamentoLocal) decifrar(v string) (string, error) {
	if !seguranca.EstaCifrado(v) {
		return v, nil
	}
	if a.cifra == nil {
		return "", errors.New("dado cifrado, mas nenhuma chave foi configurada")
	}
	return a.cifra.Decifrar(v)
}

// historicoCifrado diz se o histórico deve ser cifrado (padrão: sim).
func (a *ArmazenamentoLocal) historicoCifrado() bool {
	if a.cifra == nil {
		return false
	}
	var v string
	err := a.db.QueryRow(`SELECT valor FROM configs WHERE chave = 'criptografar_historico'`).Scan(&v)
	return err != nil || v != "0"
}

func (a *ArmazenamentoLocal) cifrarHistorico(v string) (string, error) {
	if !a.historicoCifrado() {
		return v, nil
	}
	return a.cifrar(v)
}

// migraSegredosEmTextoPuro cifra segredos que ficaram em texto puro
// (bancos criados antes da criptografia).
func (a *ArmazenamentoLocal) migraSegredosEmTextoPuro() error {
	if a.cifra == nil {
		return nil
	}
	rows, err := a.db.Query(`SELECT chave, valor FROM configs`)
	if err != nil {
		return err
	}
	pendentes := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			_ = rows.Close()
			return err
		}
		if seguranca.ChaveSecreta(k) && v != "" && !seguranca.EstaCifrado(v) {
			pendentes[k] = v
		}
	}
	_ = rows.Close()
	for k, v := range pendentes {
		if err := a.DefineConfig(k, v); err != nil {
			return err
		}
	}
	return nil
}

// --- configs ----------------------------------------------------------------

// DefineConfig insere ou atualiza uma configuração (segredos são cifrados).
func (a *ArmazenamentoLocal) DefineConfig(chave, valor string) error {
	if chave == "" {
		return errors.New("chave não pode ser vazia")
	}
	if seguranca.ChaveSecreta(chave) {
		var err error
		if valor, err = a.cifrar(valor); err != nil {
			return err
		}
	}
	_, err := a.db.Exec(
		`INSERT INTO configs (chave, valor) VALUES (?, ?)
		 ON CONFLICT(chave) DO UPDATE SET valor=excluded.valor, atualizado_em=strftime('%s', 'now')`,
		chave, valor,
	)
	return err
}

// PegaConfig retorna o valor (já decifrado) de uma configuração.
func (a *ArmazenamentoLocal) PegaConfig(chave string) (string, error) {
	var valor string
	err := a.db.QueryRow(`SELECT valor FROM configs WHERE chave = ?`, chave).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("config não encontrada: %s", chave)
	}
	if err != nil {
		return "", err
	}
	return a.decifrar(valor)
}

// ListaConfigs retorna todas as configurações (decifradas).
// ATENÇÃO: contém segredos — a API HTTP deve mascarar antes de responder.
func (a *ArmazenamentoLocal) ListaConfigs() (map[string]string, error) {
	rows, err := a.db.Query(`SELECT chave, valor FROM configs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make(map[string]string)
	for rows.Next() {
		var chave, valor string
		if err := rows.Scan(&chave, &valor); err != nil {
			return nil, err
		}
		claro, err := a.decifrar(valor)
		if err != nil {
			// Não derruba tudo: marca como ilegível.
			claro = ""
		}
		resultado[chave] = claro
	}
	return resultado, rows.Err()
}

// --- conversas --------------------------------------------------------------

// SalvaConversa persiste (ou atualiza) uma conversa.
func (a *ArmazenamentoLocal) SalvaConversa(conv interfaces.Conversa) error {
	agora := time.Now().Unix()
	if conv.CriadaEm == 0 {
		conv.CriadaEm = agora
	}
	if conv.AtualizadaEm == 0 {
		conv.AtualizadaEm = agora
	}
	titulo, err := a.cifrarHistorico(conv.Titulo)
	if err != nil {
		return err
	}
	_, err = a.db.Exec(
		`INSERT INTO conversas (id, titulo, criada_em, atualizada_em) VALUES (?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET titulo=excluded.titulo, atualizada_em=excluded.atualizada_em`,
		conv.ID, titulo, conv.CriadaEm, conv.AtualizadaEm,
	)
	return err
}

// ListaConversas retorna as conversas ordenadas pela mais recente.
func (a *ArmazenamentoLocal) ListaConversas() ([]interfaces.Conversa, error) {
	rows, err := a.db.Query(`SELECT id, titulo, criada_em, atualizada_em FROM conversas ORDER BY atualizada_em DESC, criada_em DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conversas := []interfaces.Conversa{}
	for rows.Next() {
		var c interfaces.Conversa
		if err := rows.Scan(&c.ID, &c.Titulo, &c.CriadaEm, &c.AtualizadaEm); err != nil {
			return nil, err
		}
		if c.Titulo, err = a.decifrar(c.Titulo); err != nil {
			c.Titulo = "(não foi possível decifrar)"
		}
		conversas = append(conversas, c)
	}
	return conversas, rows.Err()
}

// PegaConversa busca uma conversa pelo ID.
func (a *ArmazenamentoLocal) PegaConversa(id string) (interfaces.Conversa, error) {
	var c interfaces.Conversa
	err := a.db.QueryRow(`SELECT id, titulo, criada_em, atualizada_em FROM conversas WHERE id = ?`, id).
		Scan(&c.ID, &c.Titulo, &c.CriadaEm, &c.AtualizadaEm)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNaoEncontrado
	}
	if err != nil {
		return c, err
	}
	c.Titulo, err = a.decifrar(c.Titulo)
	return c, err
}

// RenomeiaConversa troca o título.
func (a *ArmazenamentoLocal) RenomeiaConversa(id, titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return errors.New("título vazio")
	}
	cifrado, err := a.cifrarHistorico(titulo)
	if err != nil {
		return err
	}
	res, err := a.db.Exec(`UPDATE conversas SET titulo = ?, atualizada_em = ? WHERE id = ?`, cifrado, time.Now().Unix(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// ApagaConversa remove a conversa e suas mensagens.
func (a *ArmazenamentoLocal) ApagaConversa(id string) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM mensagens WHERE conversa_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM conversas WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return tx.Commit()
}

// SalvaMensagem grava uma mensagem e atualiza a data da conversa.
func (a *ArmazenamentoLocal) SalvaMensagem(conversaID string, m interfaces.MensagemSalva) (int64, error) {
	conteudo, err := a.cifrarHistorico(m.Conteudo)
	if err != nil {
		return 0, err
	}
	if m.EnviadaEm == 0 {
		m.EnviadaEm = time.Now().Unix()
	}
	res, err := a.db.Exec(
		`INSERT INTO mensagens (conversa_id, papel, conteudo, provedor, tokens_entrada, tokens_saida, enviada_em)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		conversaID, m.Papel, conteudo, m.Provedor, m.TokensEntrada, m.TokensSaida, m.EnviadaEm,
	)
	if err != nil {
		return 0, err
	}
	_, _ = a.db.Exec(`UPDATE conversas SET atualizada_em = ? WHERE id = ?`, m.EnviadaEm, conversaID)
	return res.LastInsertId()
}

// ListaMensagens devolve o histórico de uma conversa em ordem.
func (a *ArmazenamentoLocal) ListaMensagens(conversaID string) ([]interfaces.MensagemSalva, error) {
	rows, err := a.db.Query(
		`SELECT id, papel, conteudo, provedor, tokens_entrada, tokens_saida, enviada_em
		 FROM mensagens WHERE conversa_id = ? ORDER BY id`, conversaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lista := []interfaces.MensagemSalva{}
	for rows.Next() {
		var m interfaces.MensagemSalva
		if err := rows.Scan(&m.ID, &m.Papel, &m.Conteudo, &m.Provedor, &m.TokensEntrada, &m.TokensSaida, &m.EnviadaEm); err != nil {
			return nil, err
		}
		if m.Conteudo, err = a.decifrar(m.Conteudo); err != nil {
			m.Conteudo = "(não foi possível decifrar esta mensagem)"
		}
		lista = append(lista, m)
	}
	return lista, rows.Err()
}
