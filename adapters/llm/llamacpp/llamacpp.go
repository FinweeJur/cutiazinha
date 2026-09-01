package llamacpp

import (
	"context"
	"fmt"

	"cutiazinha/core/interfaces"
)

// Clientellamacpp implementa interfaces.ILLM para um servidor llama.cpp local.
// A implementação completa usará o endpoint /v1/chat/completions do server.
type Clientellamacpp struct {
	baseURL string
	modelo  string
}

// Novo cria um adapter llama.cpp.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return &Clientellamacpp{baseURL: baseURL, modelo: modelo}
}

// Nome retorna o nome do provedor.
func (c *Clientellamacpp) Nome() string {
	return "llama.cpp"
}

// CompletaStream delega para endpoint OpenAI-compatible do server.
func (c *Clientellamacpp) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	// TODO: usar adapters/llm/openai_client.go com baseURL + /v1
	return fmt.Errorf("llama.cpp adapter ainda não implementado")
}
