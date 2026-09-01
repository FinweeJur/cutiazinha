package airllmproxy

import (
	"context"
	"fmt"

	"cutiazinha/core/interfaces"
)

// ClienteAirLLMProxy implementa interfaces.ILLM para um servidor AirLLM local.
// AirLLM é Python/PyTorch; este adapter chama o serviço via HTTP.
type ClienteAirLLMProxy struct {
	baseURL string
	modelo  string
}

// Novo cria um adapter AirLLM proxy.
func Novo(baseURL, modelo string) interfaces.ILLM {
	if baseURL == "" {
		baseURL = "http://localhost:8000"
	}
	return &ClienteAirLLMProxy{baseURL: baseURL, modelo: modelo}
}

// Nome retorna o nome do provedor.
func (c *ClienteAirLLMProxy) Nome() string {
	return "AirLLM (proxy)"
}

// CompletaStream delega para o servidor AirLLM local.
func (c *ClienteAirLLMProxy) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	return fmt.Errorf("airllm proxy adapter ainda não implementado (experimental)")
}
