package llm

import (
	"context"
	"errors"
	"strings"
	"time"

	"cutiazinha/core/interfaces"
)

// MockLLM é um provedor fictício para testes e para o modo demonstração
// (CUTIAZINHA_MOCK=1). Responde palavra por palavra, sem rede.
type MockLLM struct {
	nome     string
	Atraso   time.Duration
	Falha    error  // se definido, falha antes do 1º token
	Resposta string // se vazio, usa uma resposta padrão que ecoa a pergunta
}

// NovoMockLLM cria um LLM mock.
func NovoMockLLM(nome string) *MockLLM {
	return &MockLLM{nome: nome, Atraso: 20 * time.Millisecond}
}

// NovoMockFalho cria um mock que sempre falha (útil para testar fallback).
func NovoMockFalho(nome string) *MockLLM {
	return &MockLLM{nome: nome, Falha: errors.New("provedor indisponível (simulado)")}
}

// Nome retorna o nome do provedor.
func (m *MockLLM) Nome() string {
	return m.nome
}

// CompletaStream simula uma resposta palavra por palavra.
func (m *MockLLM) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	if m.Falha != nil {
		return m.Falha
	}
	resposta := m.Resposta
	if resposta == "" {
		ultima := ""
		for i := len(req.Mensagens) - 1; i >= 0; i-- {
			if req.Mensagens[i].Papel == "user" {
				ultima = req.Mensagens[i].Conteudo
				break
			}
		}
		resposta = "Olá! Sou a Cutiazinha (modo demonstração, " + m.nome + "). Você escreveu: " + ultima
	}
	palavras := strings.SplitAfter(resposta, " ")
	for _, palavra := range palavras {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := cb(interfaces.Evento{Tipo: interfaces.EventoDelta, Texto: palavra}); err != nil {
			return err
		}
		if m.Atraso > 0 {
			time.Sleep(m.Atraso)
		}
	}
	if err := cb(interfaces.Evento{Tipo: interfaces.EventoUso, Uso: &interfaces.Uso{Entrada: len(req.Mensagens) * 10, Saida: len(palavras)}}); err != nil {
		return err
	}
	return cb(interfaces.Evento{Tipo: interfaces.EventoFim})
}
