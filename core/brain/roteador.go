package brain

import (
	"context"
	"fmt"
	"strings"

	"cutiazinha/core/interfaces"
)

// ModoRoteamento define como as tarefas são encaminhadas.
type ModoRoteamento string

const (
	ModoAuto   ModoRoteamento = "auto"
	ModoLocal  ModoRoteamento = "local"
	ModoRemoto ModoRoteamento = "remoto"
)

// RoteadorTarefas decide se uma tarefa vai para modelo local ou remoto.
type RoteadorTarefas struct {
	Local  interfaces.ILLM
	Remoto interfaces.ILLM
	Modo   ModoRoteamento
}

// NovoRoteadorTarefas cria o roteador.
func NovoRoteadorTarefas(local, remoto interfaces.ILLM, modo ModoRoteamento) *RoteadorTarefas {
	if modo == "" {
		modo = ModoAuto
	}
	return &RoteadorTarefas{Local: local, Remoto: remoto, Modo: modo}
}

// Nome retorna o nome do roteador.
func (r *RoteadorTarefas) Nome() string {
	return "roteador"
}

// CompletaStream encaminha a requisição para o provedor escolhido.
func (r *RoteadorTarefas) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	provedor := r.escolherProvedor(req)
	if provedor == nil {
		return fmt.Errorf("nenhum provedor disponível para o modo %s", r.Modo)
	}
	if cb == nil {
		cb = func(delta string, done bool) error { return nil }
	}
	return provedor.CompletaStream(ctx, req, cb)
}

// escolherProvedor retorna o adapter adequado para a requisição.
func (r *RoteadorTarefas) escolherProvedor(req interfaces.RequisicaoChat) interfaces.ILLM {
	switch r.Modo {
	case ModoLocal:
		return r.Local
	case ModoRemoto:
		return r.Remoto
	default: // auto
		if r.Local != nil && r.tarefaSimples(req) {
			return r.Local
		}
		return r.Remoto
	}
}

// tarefaSimples classifica uma requisição como simples usando heurísticas.
func (r *RoteadorTarefas) tarefaSimples(req interfaces.RequisicaoChat) bool {
	if len(req.Mensagens) == 0 {
		return true
	}
	ultima := req.Mensagens[len(req.Mensagens)-1].Conteudo
	texto := strings.ToLower(ultima)

	// Palavras-chave de tarefas simples.
	simples := []string{
		"resuma", "resumir", "resumo",
		"traduza", "traduzir", "tradução",
		"classifique", "classificar",
		"formate", "formatar", "formatação",
		"extraia", "extrair",
		"liste", "listar",
		"defina", "definir",
		"corrija", "corrigir", "revisar", "revisão",
		"responda sim ou não", "sim ou não",
	}
	for _, s := range simples {
		if strings.Contains(texto, s) {
			return true
		}
	}

	// Tarefas complexas: código, análise, criatividade, raciocínio longo.
	complexas := []string{
		"código", "code", "programar", "função", "script",
		"análise", "analise", "analisar",
		"crie", "criar", "escreva", "escrever", "redija", "redigir",
		"explique detalhadamente", "passo a passo",
		"compare", "contraste", "avaliação", "avaliar",
	}
	for _, c := range complexas {
		if strings.Contains(texto, c) {
			return false
		}
	}

	// Se a mensagem for curta, considera simples.
	return len(ultima) < 120
}
