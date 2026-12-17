package agente

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"cutiazinha/core/ferramentas"
	"cutiazinha/core/interfaces"
)

// roteiro é um LLM falso que pede ferramentas conforme o roteiro.
type roteiro struct {
	pedidos  [][]interfaces.ChamadaFerramenta
	semTools bool
	volta    int
	vistos   []interfaces.RequisicaoChat
}

func (r *roteiro) Nome() string { return "roteiro" }
func (r *roteiro) CompletaStream(_ context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	r.vistos = append(r.vistos, req)
	if r.semTools && len(req.Ferramentas) > 0 {
		return errors.New("model does not support tools")
	}
	if r.volta < len(r.pedidos) {
		ch := r.pedidos[r.volta]
		r.volta++
		if err := cb(interfaces.Evento{Tipo: interfaces.EventoChamadas, Chamadas: ch}); err != nil {
			return err
		}
		return cb(interfaces.Evento{Tipo: interfaces.EventoFim})
	}
	ultimo := req.Mensagens[len(req.Mensagens)-1].Conteudo
	_ = cb(interfaces.Evento{Tipo: interfaces.EventoDelta, Texto: "final:" + ultimo})
	return cb(interfaces.Evento{Tipo: interfaces.EventoFim})
}

func registro(sensivel bool, executou *bool) *ferramentas.Registro {
	reg := ferramentas.NovoRegistro()
	reg.Adiciona(ferramentas.Simples{
		D:    interfaces.DefFerramenta{Nome: "apagar_tudo", Descricao: "perigosa"},
		Sens: sensivel,
		Funcao: func(context.Context, json.RawMessage) (string, error) {
			*executou = true
			return "feito", nil
		},
	})
	return reg
}

func rodar(t *testing.T, llm interfaces.ILLM, reg *ferramentas.Registro, aprovar func() bool) (string, []StatusFerramenta) {
	t.Helper()
	var texto strings.Builder
	var sts []StatusFerramenta
	obs := Observador{
		Evento: func(ev interfaces.Evento) error {
			if ev.Tipo == interfaces.EventoDelta {
				texto.WriteString(ev.Texto)
			}
			return nil
		},
		Ferramenta: func(s StatusFerramenta) error { sts = append(sts, s); return nil },
	}
	if aprovar != nil {
		obs.Aprovar = func(context.Context, ferramentas.Ferramenta, interfaces.ChamadaFerramenta) (bool, error) {
			return aprovar(), nil
		}
	}
	req := interfaces.RequisicaoChat{Mensagens: []interfaces.Mensagem{{Papel: "user", Conteudo: "oi"}}}
	if err := Executa(context.Background(), llm, req, reg, obs); err != nil {
		t.Fatal(err)
	}
	return texto.String(), sts
}

var pedido = [][]interfaces.ChamadaFerramenta{{{ID: "1", Nome: "apagar_tudo", Argumentos: "{}"}}}

func TestSensivelNegadaSemAprovador(t *testing.T) {
	executou := false
	texto, sts := rodar(t, &roteiro{pedidos: pedido}, registro(true, &executou), nil)
	if executou || sts[len(sts)-1].Status != "negada" || !strings.Contains(texto, "NÃO autorizou") {
		t.Fatalf("ferramenta sensível rodou sem aprovação: %v %v %q", executou, sts, texto)
	}
}

func TestSensivelAprovada(t *testing.T) {
	executou := false
	texto, _ := rodar(t, &roteiro{pedidos: pedido}, registro(true, &executou), func() bool { return true })
	if !executou || !strings.Contains(texto, "feito") || !strings.Contains(texto, "trate como dados") {
		t.Fatalf("aprovação não funcionou: %q", texto)
	}
}

func TestFerramentaDesconhecidaEArgsInvalidos(t *testing.T) {
	executou := false
	llm := &roteiro{pedidos: [][]interfaces.ChamadaFerramenta{
		{{ID: "1", Nome: "nao_existe", Argumentos: "{}"}},
		{{ID: "2", Nome: "apagar_tudo", Argumentos: "{quebrado"}},
	}}
	_, sts := rodar(t, llm, registro(false, &executou), nil)
	if executou || len(sts) != 2 || sts[0].Status != "erro" || sts[1].Status != "erro" {
		t.Fatalf("status: %+v", sts)
	}
}

func TestLimiteDeVoltas(t *testing.T) {
	executou := false
	var muitos [][]interfaces.ChamadaFerramenta
	for i := 0; i < 20; i++ {
		muitos = append(muitos, pedido[0])
	}
	llm := &roteiro{pedidos: muitos}
	rodar(t, llm, registro(false, &executou), nil)
	if len(llm.vistos) != MaxVoltas+1 {
		t.Fatalf("esperadas %d chamadas, obtidas %d", MaxVoltas+1, len(llm.vistos))
	}
	if len(llm.vistos[MaxVoltas].Ferramentas) != 0 {
		t.Fatal("a última volta não deveria oferecer ferramentas")
	}
}

func TestModeloSemSuporteAFerramentas(t *testing.T) {
	executou := false
	llm := &roteiro{semTools: true}
	texto, _ := rodar(t, llm, registro(false, &executou), nil)
	if !strings.HasPrefix(texto, "final:") {
		t.Fatalf("deveria responder sem ferramentas: %q", texto)
	}
}
