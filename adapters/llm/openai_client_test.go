package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cutiazinha/core/interfaces"
)

func mockOpenAIServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)
		chunks := []string{"Olá", ", ", "tudo", " bem", "?"}
		for _, c := range chunks {
			data := map[string]any{
				"choices": []map[string]any{
					{"delta": map[string]string{"content": c}},
				},
			}
			b, _ := json.Marshal(data)
			fmt.Fprintf(w, "data: %s\n\n", string(b))
			flusher.Flush()
			time.Sleep(5 * time.Millisecond)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
		flusher.Flush()
	}))
}

func TestClienteOpenAIStreaming(t *testing.T) {
	server := mockOpenAIServer()
	defer server.Close()

	client := NovoClienteOpenAI(ConfigOpenAI{
		BaseURL: server.URL + "/v1",
		APIKey:  "sk-test",
		Modelo:  "mock-model",
		Nome:    "Mock",
	})

	req := interfaces.RequisicaoChat{
		Modelo: "mock-model",
		Mensagens: []interfaces.Mensagem{
			{Papel: "user", Conteudo: "oi"},
		},
		Temperatura: 0.7,
	}

	var sb strings.Builder
	err := client.CompletaStream(context.Background(), req, func(ev interfaces.Evento) error {
		if ev.Tipo == interfaces.EventoDelta {
			sb.WriteString(ev.Texto)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("erro no streaming: %v", err)
	}

	if sb.String() != "Olá, tudo bem?" {
		t.Errorf("resposta inesperada: %s", sb.String())
	}
}

func TestProcessarSSEFerramentasEUso(t *testing.T) {
	stream := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"Vou pesquisar."}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"busca_web","arguments":"{\"consu"}}]}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"lta\":\"cutia\"}"}}]}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`data: {"choices":[],"usage":{"prompt_tokens":42,"completion_tokens":7}}`,
		`data: [DONE]`,
	}, "\n\n")
	var eventos []interfaces.Evento
	err := ProcessarSSE(strings.NewReader(stream), func(ev interfaces.Evento) error {
		eventos = append(eventos, ev)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var chamadas []interfaces.ChamadaFerramenta
	var uso *interfaces.Uso
	fins := 0
	for _, ev := range eventos {
		switch ev.Tipo {
		case interfaces.EventoChamadas:
			chamadas = ev.Chamadas
		case interfaces.EventoUso:
			uso = ev.Uso
		case interfaces.EventoFim:
			fins++
		}
	}
	if len(chamadas) != 1 || chamadas[0].Nome != "busca_web" || chamadas[0].Argumentos != `{"consulta":"cutia"}` {
		t.Fatalf("chamadas montadas errado: %+v", chamadas)
	}
	if uso == nil || uso.Entrada != 42 || uso.Saida != 7 {
		t.Fatalf("uso não lido (vem depois do finish_reason): %+v", uso)
	}
	if fins != 1 || eventos[len(eventos)-1].Tipo != interfaces.EventoFim {
		t.Fatal("deve haver exatamente um fim, no final")
	}
}

func TestErroHTTPRedigeChave(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, `{"error":"invalid key %s"}`, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	}))
	defer srv.Close()
	c := NovoClienteOpenAI(ConfigOpenAI{BaseURL: srv.URL, APIKey: "sk-super-secreta-999", Nome: "X"})
	err := c.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, func(interfaces.Evento) error { return nil })
	if err == nil || strings.Contains(err.Error(), "sk-super-secreta-999") {
		t.Fatalf("a chave vazou no erro: %v", err)
	}
}

func TestPayloadComFerramentas(t *testing.T) {
	var recebido map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&recebido)
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	c := NovoClienteOpenAI(ConfigOpenAI{BaseURL: srv.URL, Modelo: "m", Nome: "X"})
	req := interfaces.RequisicaoChat{
		Modelo: "ignorado-pela-config",
		Mensagens: []interfaces.Mensagem{
			{Papel: "assistant", ChamadasFerramenta: []interfaces.ChamadaFerramenta{{ID: "c1", Nome: "f", Argumentos: "{}"}}},
			{Papel: "tool", IDChamada: "c1", Conteudo: "ok"},
		},
		Ferramentas: []interfaces.DefFerramenta{{Nome: "f", Descricao: "d"}},
	}
	_ = c.CompletaStream(context.Background(), req, func(interfaces.Evento) error { return nil })
	if recebido["model"] != "m" || recebido["tools"] == nil {
		t.Fatalf("payload: %v", recebido)
	}
	msgs := recebido["messages"].([]any)
	if msgs[1].(map[string]any)["tool_call_id"] != "c1" || msgs[0].(map[string]any)["tool_calls"] == nil {
		t.Fatalf("mensagens de ferramenta: %v", msgs)
	}
}

func FuzzProcessarSSE(f *testing.F) {
	f.Add("data: {\"choices\":[{\"delta\":{\"content\":\"oi\"}}]}\n\ndata: [DONE]\n\n")
	f.Add("data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":99999999}]}}]}\n")
	f.Add("data: \n\n:comentario\n")
	f.Fuzz(func(t *testing.T, s string) {
		_ = ProcessarSSE(strings.NewReader(s), func(interfaces.Evento) error { return nil })
	})
}
