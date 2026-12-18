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

// RoteadorTarefas decide se uma tarefa vai para modelo local ou remoto
// e, se o provedor escolhido falhar ANTES do primeiro token, tenta os
// provedores de reserva (cadeia de fallback, ideia vinda do PicoClaw).
type RoteadorTarefas struct {
	Local  interfaces.ILLM
	Remoto interfaces.ILLM
	Modo   ModoRoteamento
	// Reserva é a cadeia de fallback, em ordem.
	Reserva []interfaces.ILLM
	// Todos lista os provedores disponíveis (para "Comparar" e seleção manual).
	Todos []interfaces.ILLM
}

// ModoPadrao é "local": por soberania digital, nada sai do computador
// sem a pessoa usuária escolher a nuvem nas Configurações.
const ModoPadrao = ModoLocal

// ModoDe interpreta o valor salvo; vazio ou desconhecido vira ModoPadrao.
func ModoDe(v string) ModoRoteamento {
	switch m := ModoRoteamento(strings.ToLower(strings.TrimSpace(v))); m {
	case ModoAuto, ModoLocal, ModoRemoto:
		return m
	}
	return ModoPadrao
}

// dicaModoLocal explica o que fazer quando nenhum modelo local responde.
const dicaModoLocal = "Nenhum modelo no seu computador respondeu. Instale e abra o Ollama (ollama.com) ou o llama.cpp, ou mude \"Onde a IA roda\" nas Configurações para usar a nuvem."

// errModoLocalSemModelo é mostrado à pessoa usuária (por isso a maiúscula).
var errModoLocalSemModelo = fmt.Errorf("%s", dicaModoLocal)

// NovoRoteadorTarefas cria o roteador.
func NovoRoteadorTarefas(local, remoto interfaces.ILLM, modo ModoRoteamento) *RoteadorTarefas {
	modo = ModoDe(string(modo))
	r := &RoteadorTarefas{Local: local, Remoto: remoto, Modo: modo}
	for _, p := range []interfaces.ILLM{local, remoto} {
		if p != nil {
			r.Todos = append(r.Todos, p)
		}
	}
	return r
}

// Nome retorna o nome do roteador.
func (r *RoteadorTarefas) Nome() string {
	return "roteador"
}

// Provedor busca um provedor pelo nome (sem diferenciar maiúsculas).
func (r *RoteadorTarefas) Provedor(nome string) interfaces.ILLM {
	for _, p := range r.Todos {
		if strings.EqualFold(p.Nome(), nome) {
			return p
		}
	}
	return nil
}

// Permitido diz se o provedor pode ser usado no modo atual
// (no modo local, só provedores locais).
func (r *RoteadorTarefas) Permitido(p interfaces.ILLM) bool {
	return r.Modo != ModoLocal || EhLocal(p)
}

// Disponiveis lista os provedores que o modo atual permite.
func (r *RoteadorTarefas) Disponiveis() []interfaces.ILLM {
	var out []interfaces.ILLM
	for _, p := range r.Todos {
		if r.Permitido(p) {
			out = append(out, p)
		}
	}
	return out
}

// CompletaStream encaminha a requisição para o provedor escolhido,
// com fallback automático para a cadeia de reserva.
func (r *RoteadorTarefas) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	if cb == nil {
		cb = func(interfaces.Evento) error { return nil }
	}
	var principal interfaces.ILLM
	if req.Provedor != "" {
		// Um provedor forçado (por preset ou pela UI) também respeita o modo:
		// em "Sempre no computador", nunca vai para a nuvem.
		if p := r.Provedor(req.Provedor); p != nil && r.Permitido(p) {
			principal = p
		}
	}
	if principal == nil {
		principal = r.escolherProvedor(req)
	}
	cadeia := r.cadeia(principal)
	if len(cadeia) == 0 {
		if r.Modo == ModoLocal {
			return errModoLocalSemModelo
		}
		return fmt.Errorf("nenhum provedor disponível para o modo %s", r.Modo)
	}

	var erros []string
	for i, p := range cadeia {
		if err := ctx.Err(); err != nil {
			return err
		}
		if i > 0 {
			aviso := fmt.Sprintf("%s não respondeu. Tentando %s.", cadeia[i-1].Nome(), p.Nome())
			if err := cb(interfaces.Evento{Tipo: interfaces.EventoAviso, Texto: aviso}); err != nil {
				return err
			}
		}
		if err := cb(interfaces.Evento{Tipo: interfaces.EventoProvedor, Texto: p.Nome()}); err != nil {
			return err
		}
		comecou := false
		err := p.CompletaStream(ctx, req, func(ev interfaces.Evento) error {
			if ev.Tipo == interfaces.EventoDelta || ev.Tipo == interfaces.EventoChamadas {
				comecou = true
			}
			return cb(ev)
		})
		if err == nil {
			return nil
		}
		// Depois do 1º token não dá para trocar de provedor sem duplicar texto.
		if comecou || ctx.Err() != nil {
			return err
		}
		erros = append(erros, fmt.Sprintf("%s: %v", p.Nome(), err))
	}
	if r.Modo == ModoLocal {
		return fmt.Errorf("%s (%s)", dicaModoLocal, strings.Join(erros, "; "))
	}
	return fmt.Errorf("todos os provedores falharam — %s", strings.Join(erros, "; "))
}

// cadeia monta [principal, reservas...] sem repetir provedor.
func (r *RoteadorTarefas) cadeia(principal interfaces.ILLM) []interfaces.ILLM {
	var out []interfaces.ILLM
	visto := map[interfaces.ILLM]bool{}
	adiciona := func(p interfaces.ILLM) {
		if p != nil && !visto[p] {
			visto[p] = true
			out = append(out, p)
		}
	}
	adiciona(principal)
	for _, p := range r.Reserva {
		// No modo local, a reserva só aceita provedores locais.
		if r.Modo == ModoLocal && !EhLocal(p) {
			continue
		}
		adiciona(p)
	}
	return out
}

// escolherProvedor retorna o adapter adequado para a requisição.
func (r *RoteadorTarefas) escolherProvedor(req interfaces.RequisicaoChat) interfaces.ILLM {
	switch r.Modo {
	case ModoLocal:
		// "Sempre local" nunca cai para a nuvem: privacidade em primeiro lugar.
		return r.Local
	case ModoRemoto:
		if r.Remoto != nil {
			return r.Remoto
		}
		return r.Local
	default: // auto
		if r.Local != nil && (r.Remoto == nil || r.tarefaSimples(req)) {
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
	ultima := ""
	for i := len(req.Mensagens) - 1; i >= 0; i-- {
		if req.Mensagens[i].Papel == "user" {
			ultima = req.Mensagens[i].Conteudo
			break
		}
	}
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
