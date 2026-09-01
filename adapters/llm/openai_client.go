package llm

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

// ConfigOpenAI agrupa parâmetros para um cliente OpenAI-compatible.
type ConfigOpenAI struct {
	BaseURL   string
	APIKey    string
	Modelo    string
	Nome      string
	Cliente   *http.Client // opcional; padrão http.DefaultClient
}

// ClienteOpenAI implementa interfaces.ILLM para qualquer endpoint OpenAI-compatible.
type ClienteOpenAI struct {
	cfg ConfigOpenAI
}

// NovoClienteOpenAI cria um novo cliente genérico.
func NovoClienteOpenAI(cfg ConfigOpenAI) *ClienteOpenAI {
	if cfg.Cliente == nil {
		cfg.Cliente = http.DefaultClient
	}
	return &ClienteOpenAI{cfg: cfg}
}

// Nome retorna o nome amigável do provedor.
func (c *ClienteOpenAI) Nome() string {
	return c.cfg.Nome
}

// CompletaStream envia a requisição e chama o callback para cada delta.
func (c *ClienteOpenAI) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	payload, err := c.montarPayload(req)
	if err != nil {
		return fmt.Errorf("falha ao montar payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("falha ao criar request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	resp, err := c.cfg.Cliente.Do(httpReq)
	if err != nil {
		return fmt.Errorf("falha na requisição: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.lerErro(resp)
	}

	return c.processarSSE(resp.Body, cb)
}

func (c *ClienteOpenAI) montarPayload(req interfaces.RequisicaoChat) ([]byte, error) {
	mensagens := make([]map[string]any, len(req.Mensagens))
	for i, m := range req.Mensagens {
		mensagens[i] = map[string]any{
			"role":    m.Papel,
			"content": m.Conteudo,
		}
	}
	payload := map[string]any{
		"model":             c.cfg.Modelo,
		"messages":          mensagens,
		"stream":            true,
		"temperature":       req.Temperatura,
		"stream_options":    map[string]any{"include_usage": true},
	}
	return json.Marshal(payload)
}

func (c *ClienteOpenAI) processarSSE(r io.Reader, cb interfaces.RespostaStreaming) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	for scanner.Scan() {
		linha := scanner.Text()
		if !strings.HasPrefix(linha, "data: ") {
			continue
		}
		data := strings.TrimPrefix(linha, "data: ")
		if data == "[DONE]" {
			return cb("", true)
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue // ignora chunks malformados em streams
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				if err := cb(choice.Delta.Content, false); err != nil {
					return err
				}
			}
			if choice.FinishReason != "" && choice.FinishReason != "null" {
				return cb("", true)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("erro ao ler stream: %w", err)
	}
	return cb("", true)
}

func (c *ClienteOpenAI) lerErro(resp *http.Response) error {
	// Limita leitura do corpo de erro a 4KB para não estourar memória.
	buf := make([]byte, 4096)
	n, _ := io.ReadFull(resp.Body, buf)
	return fmt.Errorf("status %d: %s", resp.StatusCode, string(buf[:n]))
}
