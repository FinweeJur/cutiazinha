package generic

import (
	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// Novo cria um adapter para um endpoint OpenAI-compatible qualquer.
func Novo(baseURL, apiKey, modelo, nome string) interfaces.ILLM {
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Modelo:  modelo,
		Nome:    nome,
	})
}
