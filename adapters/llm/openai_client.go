package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

// ConfigOpenAI agrupa parâmetros para um cliente OpenAI-compatible.
type ConfigOpenAI struct {
	BaseURL string
	APIKey  string
	Modelo  string
	Nome    string
	Cliente *http.Client // opcional
}

// ClienteOpenAI implementa interfaces.ILLM para qualquer endpoint OpenAI-compatible
// (DeepSeek, Maritaca, Ollama /v1, llama.cpp server, vLLM, LocalAI...).
type ClienteOpenAI struct {
	cfg ConfigOpenAI
}

// clientePadrao tem timeout de conexão, mas não de leitura total
// (respostas em streaming podem demorar).
var clientePadrao = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second,
		IdleConnTimeout:       90 * time.Second,
	},
}

// NovoClienteOpenAI cria um novo cliente genérico.
func NovoClienteOpenAI(cfg ConfigOpenAI) *ClienteOpenAI {
	if cfg.Cliente == nil {
		cfg.Cliente = clientePadrao
	}
	cfg.BaseURL = strings.TrimSuffix(cfg.BaseURL, "/")
	return &ClienteOpenAI{cfg: cfg}
}

// Nome retorna o nome amigável do provedor.
func (c *ClienteOpenAI) Nome() string {
	return c.cfg.Nome
}

// CompletaStream envia a requisição e chama o callback para cada evento.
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
	httpReq.Header.Set("Accept", "text/event-stream")
	if c.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	resp, err := c.cfg.Cliente.Do(httpReq)
	if err != nil {
		return fmt.Errorf("falha ao conectar em %s: %s", c.cfg.Nome, seguranca.Redige(err.Error(), c.cfg.APIKey))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.lerErro(resp)
	}

	return ProcessarSSE(resp.Body, cb)
}

func (c *ClienteOpenAI) montarPayload(req interfaces.RequisicaoChat) ([]byte, error) {
	mensagens := make([]map[string]any, 0, len(req.Mensagens))
	for _, m := range req.Mensagens {
		item := map[string]any{"role": m.Papel, "content": m.Conteudo}
		if len(m.ChamadasFerramenta) > 0 {
			calls := make([]map[string]any, len(m.ChamadasFerramenta))
			for i, ch := range m.ChamadasFerramenta {
				calls[i] = map[string]any{
					"id":   ch.ID,
					"type": "function",
					"function": map[string]any{
						"name":      ch.Nome,
						"arguments": ch.Argumentos,
					},
				}
			}
			item["tool_calls"] = calls
		}
		if m.IDChamada != "" {
			item["tool_call_id"] = m.IDChamada
		}
		mensagens = append(mensagens, item)
	}
	// O modelo vem da configuração do provedor (não da UI), para que o
	// fallback entre provedores não mande o nome de modelo errado.
	payload := map[string]any{
		"model":          c.cfg.Modelo,
		"messages":       mensagens,
		"stream":         true,
		"stream_options": map[string]any{"include_usage": true},
	}
	if req.Temperatura > 0 {
		payload["temperature"] = req.Temperatura
	}
	if len(req.Ferramentas) > 0 {
		tools := make([]map[string]any, len(req.Ferramentas))
		for i, f := range req.Ferramentas {
			params := f.Parametros
			if len(params) == 0 {
				params = json.RawMessage(`{"type":"object","properties":{}}`)
			}
			tools[i] = map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        f.Nome,
					"description": f.Descricao,
					"parameters":  params,
				},
			}
		}
		payload["tools"] = tools
	}
	return json.Marshal(payload)
}

type chunkSSE struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// ProcessarSSE lê um stream SSE OpenAI-compatible e emite eventos:
// deltas de texto, chamadas de ferramenta montadas, uso de tokens e fim.
//
// Detalhe importante: o chunk de "usage" chega DEPOIS do finish_reason,
// por isso só encerramos no [DONE] ou no fim do corpo.
func ProcessarSSE(r io.Reader, cb interfaces.RespostaStreaming) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	type parcial struct {
		id, nome string
		args     strings.Builder
	}
	chamadas := map[int]*parcial{}
	var uso *interfaces.Uso

	finalizar := func() error {
		if len(chamadas) > 0 {
			idx := make([]int, 0, len(chamadas))
			for i := range chamadas {
				idx = append(idx, i)
			}
			sort.Ints(idx)
			lista := make([]interfaces.ChamadaFerramenta, 0, len(idx))
			for _, i := range idx {
				p := chamadas[i]
				if p.nome == "" {
					continue
				}
				id := p.id
				if id == "" {
					id = fmt.Sprintf("chamada_%d", i)
				}
				lista = append(lista, interfaces.ChamadaFerramenta{ID: id, Nome: p.nome, Argumentos: p.args.String()})
			}
			if len(lista) > 0 {
				if err := cb(interfaces.Evento{Tipo: interfaces.EventoChamadas, Chamadas: lista}); err != nil {
					return err
				}
			}
		}
		if uso != nil {
			if err := cb(interfaces.Evento{Tipo: interfaces.EventoUso, Uso: uso}); err != nil {
				return err
			}
		}
		return cb(interfaces.Evento{Tipo: interfaces.EventoFim})
	}

	for scanner.Scan() {
		linha := strings.TrimRight(scanner.Text(), "\r")
		if !strings.HasPrefix(linha, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(linha, "data:"))
		if data == "[DONE]" {
			return finalizar()
		}

		var chunk chunkSSE
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue // ignora chunks malformados
		}
		if chunk.Usage != nil {
			uso = &interfaces.Uso{Entrada: chunk.Usage.PromptTokens, Saida: chunk.Usage.CompletionTokens}
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				if err := cb(interfaces.Evento{Tipo: interfaces.EventoDelta, Texto: choice.Delta.Content}); err != nil {
					return err
				}
			}
			for _, tc := range choice.Delta.ToolCalls {
				if tc.Index < 0 || tc.Index > 64 {
					continue
				}
				p := chamadas[tc.Index]
				if p == nil {
					p = &parcial{}
					chamadas[tc.Index] = p
				}
				if tc.ID != "" {
					p.id = tc.ID
				}
				if tc.Function.Name != "" {
					p.nome = tc.Function.Name
				}
				if p.args.Len() < 256*1024 {
					p.args.WriteString(tc.Function.Arguments)
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("erro ao ler stream: %w", err)
	}
	return finalizar()
}

func (c *ClienteOpenAI) lerErro(resp *http.Response) error {
	// Limita leitura do corpo de erro a 4KB e remove segredos da mensagem.
	buf, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return &ErroHTTP{
		Provedor: c.cfg.Nome,
		Status:   resp.StatusCode,
		Corpo:    seguranca.Redige(string(buf), c.cfg.APIKey),
	}
}

// ErroHTTP é um erro de status vindo do provedor.
type ErroHTTP struct {
	Provedor string
	Status   int
	Corpo    string
}

func (e *ErroHTTP) Error() string {
	return fmt.Sprintf("%s respondeu status %d: %s", e.Provedor, e.Status, e.Corpo)
}
