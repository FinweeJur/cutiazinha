// Package llamacpp conecta ao llama-server (llama.cpp), que expõe uma API
// compatível com OpenAI em /v1. 100% local e livre (MIT).
package llamacpp

import (
	"strings"

	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// Novo cria um adapter llama.cpp.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = "http://localhost:8081"
	}
	if modelo == "" {
		modelo = "local" // o llama-server ignora o nome e usa o modelo carregado
	}
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: strings.TrimSuffix(baseURL, "/") + "/v1",
		Modelo:  modelo,
		Nome:    "llama.cpp",
	})
}
