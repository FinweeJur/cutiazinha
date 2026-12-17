package brain

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

func TestArmazenamentoConfig(t *testing.T) {
	a, err := NovoArmazenamentoLocal(":memory:")
	if err != nil {
		t.Fatalf("falha ao criar storage: %v", err)
	}

	if err := a.DefineConfig("deepseek_api_key", "sk-123"); err != nil {
		t.Fatalf("falha ao definir config: %v", err)
	}

	valor, err := a.PegaConfig("deepseek_api_key")
	if err != nil {
		t.Fatalf("falha ao pegar config: %v", err)
	}
	if valor != "sk-123" {
		t.Errorf("valor incorreto: esperado sk-123, obtido %s", valor)
	}

	configs, err := a.ListaConfigs()
	if err != nil {
		t.Fatalf("falha ao listar configs: %v", err)
	}
	if len(configs) != 1 {
		t.Errorf("esperada 1 config, obtidas %d", len(configs))
	}
}

func TestArmazenamentoConversa(t *testing.T) {
	a, err := NovoArmazenamentoLocal(":memory:")
	if err != nil {
		t.Fatalf("falha ao criar storage: %v", err)
	}

	conv := interfaces.Conversa{
		ID:           "conv-1",
		Titulo:       "Primeira conversa",
		CriadaEm:     1700000000,
		AtualizadaEm: 1700000000,
	}
	if err := a.SalvaConversa(conv); err != nil {
		t.Fatalf("falha ao salvar conversa: %v", err)
	}

	conversas, err := a.ListaConversas()
	if err != nil {
		t.Fatalf("falha ao listar conversas: %v", err)
	}
	if len(conversas) != 1 {
		t.Fatalf("esperada 1 conversa, obtidas %d", len(conversas))
	}
	if conversas[0].Titulo != "Primeira conversa" {
		t.Errorf("título incorreto: %s", conversas[0].Titulo)
	}
}

func cifraTeste(t *testing.T) *seguranca.Cifra {
	c, err := seguranca.NovaCifra(bytes.Repeat([]byte{5}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSegredosCifradosEmRepouso(t *testing.T) {
	a, _ := NovoArmazenamentoLocal(":memory:", ComCifra(cifraTeste(t)))
	_ = a.DefineConfig("deepseek_api_key", "sk-segredo")
	_ = a.DefineConfig("idioma", "pt-BR")
	var bruto, idioma string
	a.DB().QueryRow(`SELECT valor FROM configs WHERE chave='deepseek_api_key'`).Scan(&bruto)
	a.DB().QueryRow(`SELECT valor FROM configs WHERE chave='idioma'`).Scan(&idioma)
	if !seguranca.EstaCifrado(bruto) || idioma != "pt-BR" {
		t.Fatalf("bruto=%q idioma=%q", bruto, idioma)
	}
	if v, _ := a.PegaConfig("deepseek_api_key"); v != "sk-segredo" {
		t.Fatalf("decifrar: %q", v)
	}
}

func TestMigraSegredoEmTextoPuro(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "x.db")
	antigo, _ := NovoArmazenamentoLocal(caminho) // sem cifra (versão antiga)
	_ = antigo.DefineConfig("maritaca_api_key", "sk-antiga")
	antigo.Fecha()

	novo, err := NovoArmazenamentoLocal(caminho, ComCifra(cifraTeste(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer novo.Fecha()
	var bruto string
	novo.DB().QueryRow(`SELECT valor FROM configs WHERE chave='maritaca_api_key'`).Scan(&bruto)
	if !seguranca.EstaCifrado(bruto) {
		t.Fatal("segredo antigo não foi migrado para cifrado")
	}
	if v, _ := novo.PegaConfig("maritaca_api_key"); v != "sk-antiga" {
		t.Fatalf("valor migrado: %q", v)
	}
	info, _ := os.Stat(caminho)
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("banco com permissão aberta: %v", info.Mode().Perm())
	}
}

func TestHistoricoCifradoEOpcional(t *testing.T) {
	a, _ := NovoArmazenamentoLocal(":memory:", ComCifra(cifraTeste(t)))
	_ = a.SalvaConversa(interfaces.Conversa{ID: "c", Titulo: "segredo de família"})
	_, _ = a.SalvaMensagem("c", interfaces.MensagemSalva{Papel: "user", Conteudo: "receita da vó", TokensEntrada: 3})
	var titulo, conteudo string
	a.DB().QueryRow(`SELECT titulo FROM conversas`).Scan(&titulo)
	a.DB().QueryRow(`SELECT conteudo FROM mensagens`).Scan(&conteudo)
	if !seguranca.EstaCifrado(titulo) || !seguranca.EstaCifrado(conteudo) {
		t.Fatal("histórico em texto puro")
	}
	msgs, _ := a.ListaMensagens("c")
	if msgs[0].Conteudo != "receita da vó" || msgs[0].TokensEntrada != 3 {
		t.Fatalf("leitura: %+v", msgs)
	}
	// Desligar a cifra do histórico vale para mensagens novas.
	_ = a.DefineConfig("criptografar_historico", "0")
	_, _ = a.SalvaMensagem("c", interfaces.MensagemSalva{Papel: "assistant", Conteudo: "aberta"})
	var ultima string
	a.DB().QueryRow(`SELECT conteudo FROM mensagens ORDER BY id DESC LIMIT 1`).Scan(&ultima)
	if ultima != "aberta" {
		t.Fatalf("esperado texto puro, obtido %q", ultima)
	}
}

func TestApagaConversaLevaMensagens(t *testing.T) {
	a, _ := NovoArmazenamentoLocal(":memory:")
	_ = a.SalvaConversa(interfaces.Conversa{ID: "c", Titulo: "t"})
	_, _ = a.SalvaMensagem("c", interfaces.MensagemSalva{Papel: "user", Conteudo: "x"})
	if err := a.ApagaConversa("c"); err != nil {
		t.Fatal(err)
	}
	var n int
	a.DB().QueryRow(`SELECT COUNT(*) FROM mensagens`).Scan(&n)
	if n != 0 {
		t.Fatal("mensagens órfãs ficaram no banco")
	}
	if err := a.ApagaConversa("c"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("esperado ErrNaoEncontrado: %v", err)
	}
}

func TestMigracoesIdempotentes(t *testing.T) {
	a, _ := NovoArmazenamentoLocal(":memory:")
	if err := a.Inicializa(); err != nil {
		t.Fatalf("reaplicar migrações: %v", err)
	}
	var v int
	a.DB().QueryRow(`SELECT versao FROM schema_version`).Scan(&v)
	if v != len(migracoes) {
		t.Fatalf("versão %d, esperada %d", v, len(migracoes))
	}
}
