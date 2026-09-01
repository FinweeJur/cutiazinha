package brain

import (
	"database/sql"
	"errors"
	"fmt"

	"cutiazinha/core/interfaces"

	_ "modernc.org/sqlite"
)

// ArmazenamentoLocal implementa IStorage usando SQLite.
type ArmazenamentoLocal struct {
	db *sql.DB
}

// NovoArmazenamentoLocal cria uma instância de storage com o caminho do banco.
// Use ":memory:" para testes ou um caminho de arquivo para persistência.
func NovoArmazenamentoLocal(caminho string) (*ArmazenamentoLocal, error) {
	db, err := sql.Open("sqlite", caminho)
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir sqlite: %w", err)
	}
	a := &ArmazenamentoLocal{db: db}
	if err := a.Inicializa(); err != nil {
		return nil, err
	}
	return a, nil
}

// Inicializa cria as tabelas necessárias.
func (a *ArmazenamentoLocal) Inicializa() error {
	schema := `
CREATE TABLE IF NOT EXISTS configs (
	chave TEXT PRIMARY KEY,
	valor TEXT NOT NULL,
	atualizado_em INTEGER DEFAULT (strftime('%s', 'now'))
);

CREATE TABLE IF NOT EXISTS conversas (
	id TEXT PRIMARY KEY,
	titulo TEXT NOT NULL,
	criada_em INTEGER DEFAULT (strftime('%s', 'now')),
	atualizada_em INTEGER DEFAULT (strftime('%s', 'now'))
);

CREATE TABLE IF NOT EXISTS mensagens (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	conversa_id TEXT NOT NULL,
	papel TEXT NOT NULL,
	conteudo TEXT NOT NULL,
	enviada_em INTEGER DEFAULT (strftime('%s', 'now')),
	FOREIGN KEY (conversa_id) REFERENCES conversas(id) ON DELETE CASCADE
);
`
	_, err := a.db.Exec(schema)
	return err
}

// DefineConfig insere ou atualiza uma configuração.
func (a *ArmazenamentoLocal) DefineConfig(chave, valor string) error {
	if chave == "" {
		return errors.New("chave não pode ser vazia")
	}
	_, err := a.db.Exec(
		`INSERT INTO configs (chave, valor) VALUES (?, ?)
		 ON CONFLICT(chave) DO UPDATE SET valor=excluded.valor, atualizado_em=strftime('%s', 'now')`,
		chave, valor,
	)
	return err
}

// PegaConfig retorna o valor de uma configuração.
func (a *ArmazenamentoLocal) PegaConfig(chave string) (string, error) {
	var valor string
	err := a.db.QueryRow(`SELECT valor FROM configs WHERE chave = ?`, chave).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("config não encontrada: %s", chave)
	}
	return valor, err
}

// ListaConfigs retorna todas as configurações.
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
		resultado[chave] = valor
	}
	return resultado, rows.Err()
}

// SalvaConversa persiste uma conversa.
func (a *ArmazenamentoLocal) SalvaConversa(conv interfaces.Conversa) error {
	_, err := a.db.Exec(
		`INSERT INTO conversas (id, titulo, criada_em, atualizada_em) VALUES (?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET titulo=excluded.titulo, atualizada_em=excluded.atualizada_em`,
		conv.ID, conv.Titulo, conv.CriadaEm, conv.AtualizadaEm,
	)
	return err
}

// ListaConversas retorna as conversas ordenadas pela mais recente.
func (a *ArmazenamentoLocal) ListaConversas() ([]interfaces.Conversa, error) {
	rows, err := a.db.Query(`SELECT id, titulo, criada_em, atualizada_em FROM conversas ORDER BY atualizada_em DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversas []interfaces.Conversa
	for rows.Next() {
		var c interfaces.Conversa
		if err := rows.Scan(&c.ID, &c.Titulo, &c.CriadaEm, &c.AtualizadaEm); err != nil {
			return nil, err
		}
		conversas = append(conversas, c)
	}
	return conversas, rows.Err()
}
