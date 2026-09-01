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
	err := client.CompletaStream(context.Background(), req, func(delta string, done bool) error {
		if !done {
			sb.WriteString(delta)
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
