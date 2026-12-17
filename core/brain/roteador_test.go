package brain

import (
	"context"
	"errors"
	"testing"

	"cutiazinha/core/interfaces"
)

// mockLLM registra se foi chamado.
type mockLLM struct {
	nome       string
	foiChamado bool
}

func (m *mockLLM) Nome() string { return m.nome }
func (m *mockLLM) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	m.foiChamado = true
	if err := cb(interfaces.Evento{Tipo: interfaces.EventoDelta, Texto: "ok"}); err != nil {
		return err
	}
	return cb(interfaces.Evento{Tipo: interfaces.EventoFim})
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

// falhaDepois emite um token e depois falha.
type falhaDepois struct{ chamado bool }

func (f *falhaDepois) Nome() string { return "meio-caminho" }
func (f *falhaDepois) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	f.chamado = true
	_ = cb(interfaces.Evento{Tipo: interfaces.EventoDelta, Texto: "parcial"})
	return errors.New("caiu no meio")
}

type falhaAntes struct{ mockLLM }

func (f *falhaAntes) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	f.foiChamado = true
	return errors.New("fora do ar")
}

type marcado struct {
	interfaces.ILLM
	local bool
}

func (m marcado) Local() bool { return m.local }

func TestFallbackAntesDoPrimeiroToken(t *testing.T) {
	quebrado := &falhaAntes{mockLLM{nome: "quebrado"}}
	reserva := &mockLLM{nome: "reserva"}
	r := NovoRoteadorTarefas(nil, quebrado, ModoRemoto)
	r.Reserva = []interfaces.ILLM{quebrado, reserva}
	var avisos []string
	err := r.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, func(ev interfaces.Evento) error {
		if ev.Tipo == interfaces.EventoAviso {
			avisos = append(avisos, ev.Texto)
		}
		return nil
	})
	if err != nil || !reserva.foiChamado || len(avisos) != 1 {
		t.Fatalf("fallback falhou: %v %v %v", err, reserva.foiChamado, avisos)
	}
}

func TestSemFallbackDepoisDoPrimeiroToken(t *testing.T) {
	meio := &falhaDepois{}
	reserva := &mockLLM{nome: "reserva"}
	r := NovoRoteadorTarefas(nil, meio, ModoRemoto)
	r.Reserva = []interfaces.ILLM{reserva}
	err := r.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, nil)
	if err == nil || reserva.foiChamado {
		t.Fatal("não deve trocar de provedor depois de começar a responder")
	}
}

func TestModoLocalNuncaUsaNuvem(t *testing.T) {
	local := &falhaAntes{mockLLM{nome: "local"}}
	nuvem := &mockLLM{nome: "nuvem"}
	localM := marcado{local, true}
	nuvemM := marcado{nuvem, false}
	r := NovoRoteadorTarefas(localM, nuvemM, ModoLocal)
	r.Reserva = []interfaces.ILLM{localM, nuvemM}
	err := r.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, nil)
	if err == nil || nuvem.foiChamado {
		t.Fatal("modo local caiu para a nuvem!")
	}
}

func TestProvedorForcado(t *testing.T) {
	a := &mockLLM{nome: "A"}
	b := &mockLLM{nome: "B"}
	r := NovoRoteadorTarefas(a, b, ModoAuto)
	_ = r.CompletaStream(context.Background(), interfaces.RequisicaoChat{Provedor: "b"}, nil)
	if !b.foiChamado || a.foiChamado {
		t.Fatal("provedor forçado não respeitado")
	}
}

func TestMontaRoteadorMock(t *testing.T) {
	t.Setenv("CUTIAZINHA_MOCK", "1")
	s, _ := NovoArmazenamentoLocal(":memory:")
	r := MontaRoteador(s)
	if len(r.Todos) != 2 || !EhLocal(r.Local) || EhLocal(r.Remoto) {
		t.Fatalf("montagem mock: %+v", r)
	}
}

func TestMontaRoteadorLocalPrimeiro(t *testing.T) {
	t.Setenv("CUTIAZINHA_MOCK", "")
	s, _ := NovoArmazenamentoLocal(":memory:")
	_ = s.DefineConfig("deepseek_api_key", "sk-x")
	_ = s.DefineConfig("generico_base_url", "http://127.0.0.1:9999")
	r := MontaRoteador(s)
	if r.Reserva[0].Nome() != "Ollama" || !EhLocal(r.Provedor("Personalizado")) || EhLocal(r.Provedor("DeepSeek")) {
		t.Fatalf("ordem/locais errados: %v", r.Reserva)
	}
	_ = s.DefineConfig("fallback_ativo", "0")
	if len(MontaRoteador(s).Reserva) != 0 {
		t.Fatal("fallback desligado ainda tem reserva")
	}
}
