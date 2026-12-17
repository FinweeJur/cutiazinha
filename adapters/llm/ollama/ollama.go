// Package ollama conecta ao Ollama local pela API compatível com OpenAI
// (/v1/chat/completions), que suporta streaming, ferramentas e contagem de tokens.
package ollama

import (
	"strings"

	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// Novo cria um adapter Ollama.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if modelo == "" {
		modelo = "llama3.2:3b"
	}
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: strings.TrimSuffix(baseURL, "/") + "/v1",
		Modelo:  modelo,
		Nome:    "Ollama",
	})
}
