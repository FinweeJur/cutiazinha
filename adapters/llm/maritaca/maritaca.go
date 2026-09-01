package maritaca

import (
	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// Novo cria um adapter para a API Maritaca AI.
func Novo(apiKey, modelo string) interfaces.ILLM {
	if modelo == "" {
		modelo = "sabia-3"
	}
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: "https://chat.maritaca.ai/api",
		APIKey:  apiKey,
		Modelo:  modelo,
		Nome:    "Maritaca",
	})
}
