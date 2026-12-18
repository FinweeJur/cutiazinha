// Package ollama conecta ao Ollama local pela API compatível com OpenAI
// (/v1/chat/completions), que suporta streaming, ferramentas e contagem de tokens.
package ollama

import (
	"strings"

	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// URLPadrao é onde o Ollama escuta quando instalado no próprio computador.
const URLPadrao = "http://localhost:11434"

// ModeloPadrao é leve (cerca de 2 GB) e roda em computadores modestos.
const ModeloPadrao = "llama3.2:3b"

// Novo cria um adapter Ollama.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = URLPadrao
	}
	if modelo == "" {
		modelo = ModeloPadrao
	}
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: strings.TrimSuffix(baseURL, "/") + "/v1",
		Modelo:  modelo,
		Nome:    "Ollama",
	})
}
