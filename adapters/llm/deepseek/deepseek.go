package deepseek

import (
	"cutiazinha/adapters/llm"
	"cutiazinha/core/interfaces"
)

// Novo cria um adapter para a API DeepSeek.
func Novo(apiKey, modelo string) interfaces.ILLM {
	if modelo == "" {
		modelo = "deepseek-chat"
	}
	return llm.NovoClienteOpenAI(llm.ConfigOpenAI{
		BaseURL: "https://api.deepseek.com/v1",
		APIKey:  apiKey,
		Modelo:  modelo,
		Nome:    "DeepSeek",
	})
}
