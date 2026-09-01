package llm

import (
	"context"
	"strings"
	"time"

	"cutiazinha/core/interfaces"
)

// MockLLM é um provedor fictício para testes de streaming.
type MockLLM struct {
	nome string
}

// NovoMockLLM cria um LLM mock.
func NovoMockLLM(nome string) *MockLLM {
	return &MockLLM{nome: nome}
}

// Nome retorna o nome do provedor.
func (m *MockLLM) Nome() string {
	return m.nome
}

// CompletaStream simula uma resposta letra por letra.
func (m *MockLLM) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	resposta := "Olá! Sou a Cutiazinha, sua assistente brasileira. Em que posso ajudar?"
	palavras := strings.Split(resposta, " ")
	for _, palavra := range palavras {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := cb(palavra+" ", false); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return cb("", true)
}
