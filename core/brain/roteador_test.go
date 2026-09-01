package brain

import (
	"context"
	"testing"

	"cutiazinha/core/interfaces"
)

// mockLLM registra se foi chamado.
type mockLLM struct {
	nome      string
	foiChamado bool
}

func (m *mockLLM) Nome() string { return m.nome }
func (m *mockLLM) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	m.foiChamado = true
	return cb("ok", true)
}

func TestRoteadorModoLocal(t *testing.T) {
	local := &mockLLM{nome: "local"}
	remoto := &mockLLM{nome: "remoto"}
	r := NovoRoteadorTarefas(local, remoto, ModoLocal)

	_ = r.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, nil)
	if !local.foiChamado {
		t.Error("esperado que o provider local fosse chamado no modo local")
	}
	if remoto.foiChamado {
		t.Error("provider remoto não deveria ser chamado no modo local")
	}
}

func TestRoteadorModoRemoto(t *testing.T) {
	local := &mockLLM{nome: "local"}
	remoto := &mockLLM{nome: "remoto"}
	r := NovoRoteadorTarefas(local, remoto, ModoRemoto)

	_ = r.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, nil)
	if local.foiChamado {
		t.Error("provider local não deveria ser chamado no modo remoto")
	}
	if !remoto.foiChamado {
		t.Error("esperado que o provider remoto fosse chamado no modo remoto")
	}
}

func TestRoteadorAutoSimples(t *testing.T) {
	local := &mockLLM{nome: "local"}
	remoto := &mockLLM{nome: "remoto"}
	r := NovoRoteadorTarefas(local, remoto, ModoAuto)

	req := interfaces.RequisicaoChat{
		Mensagens: []interfaces.Mensagem{{Papel: "user", Conteudo: "Resuma este texto"}},
	}
	_ = r.CompletaStream(context.Background(), req, nil)
	if !local.foiChamado {
		t.Error("tarefa simples deveria ir para local")
	}
}

func TestRoteadorAutoComplexa(t *testing.T) {
	local := &mockLLM{nome: "local"}
	remoto := &mockLLM{nome: "remoto"}
	r := NovoRoteadorTarefas(local, remoto, ModoAuto)

	req := interfaces.RequisicaoChat{
		Mensagens: []interfaces.Mensagem{{Papel: "user", Conteudo: "Escreva uma função em Go para ordenar uma lista"}},
	}
	_ = r.CompletaStream(context.Background(), req, nil)
	if !remoto.foiChamado {
		t.Error("tarefa complexa deveria ir para remoto")
	}
}

func TestClassificacaoMensagemCurta(t *testing.T) {
	r := NovoRoteadorTarefas(nil, nil, ModoAuto)
	req := interfaces.RequisicaoChat{
		Mensagens: []interfaces.Mensagem{{Papel: "user", Conteudo: "Oi"}},
	}
	if !r.tarefaSimples(req) {
		t.Error("mensagem curta deveria ser classificada como simples")
	}
}
