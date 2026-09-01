package brain

import (
	"testing"

	"cutiazinha/core/interfaces"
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
