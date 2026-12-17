// Package airllmproxy conecta a um serviço AirLLM local (Python) exposto
// com API compatível com OpenAI. Experimental.
package airllmproxy

import (
	"strings"

	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// Novo cria um adapter AirLLM proxy.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = "http://localhost:8000"
	}
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: strings.TrimSuffix(baseURL, "/") + "/v1",
		Modelo:  modelo,
		Nome:    "AirLLM (proxy)",
	})
}
