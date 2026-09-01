package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"cutiazinha/core/interfaces"
)

// ClienteOllama implementa interfaces.ILLM para Ollama local.
type ClienteOllama struct {
	baseURL string
	modelo  string
	cliente *http.Client
}

// Novo cria um adapter Ollama.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if modelo == "" {
		modelo = "llama3.1:8b"
	}
	return &ClienteOllama{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		modelo:  modelo,
		cliente: http.DefaultClient,
	}
}

// Nome retorna o nome do provedor.
func (c *ClienteOllama) Nome() string {
	return "Ollama"
}

// CompletaStream envia para /api/chat e processa NDJSON stream.
func (c *ClienteOllama) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	mensagens := make([]map[string]any, len(req.Mensagens))
	for i, m := range req.Mensagens {
		mensagens[i] = map[string]any{
			"role":    m.Papel,
			"content": m.Conteudo,
		}
	}
	payload := map[string]any{
		"model":  c.modelo,
		"messages": mensagens,
		"stream": true,
		"options": map[string]any{
			"temperature": req.Temperatura,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.cliente.Do(httpReq)
	if err != nil {
		return fmt.Errorf("falha ao conectar no Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		buf := make([]byte, 4096)
		n, _ := io.ReadFull(resp.Body, buf)
		return fmt.Errorf("ollama status %d: %s", resp.StatusCode, string(buf[:n]))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var chunk struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
			Done bool `json:"done"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &chunk); err != nil {
			continue
		}
		if chunk.Message.Content != "" {
			if err := cb(chunk.Message.Content, false); err != nil {
				return err
			}
		}
		if chunk.Done {
			return cb("", true)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("erro ao ler stream do Ollama: %w", err)
	}
	return cb("", true)
}
