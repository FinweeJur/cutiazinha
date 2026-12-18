package router

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"cutiazinha/core/agente"
	"cutiazinha/core/brain"
	"cutiazinha/core/ferramentas"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
	"cutiazinha/core/skills"
)

// Limites do chat.
const (
	limiteCorpoChat  = 4 << 20 // 4 MB de histórico por requisição
	maxMensagensChat = 200
	tempoAprovacao   = 5 * time.Minute
	// Argumentos maiores que isso não cabem numa revisão humana honesta:
	// a ferramenta é negada em vez de mostrar só um pedaço.
	maxArgsAprovacao  = 16 << 10
	maxTituloConversa = 60
)

// escritorSSE escreve eventos SSE com dados em JSON (seguro contra quebras
// de linha e injeção de eventos). É seguro para uso concorrente.
type escritorSSE struct {
	mu sync.Mutex
	w  http.ResponseWriter
	f  http.Flusher
}

func novoEscritorSSE(w http.ResponseWriter) (*escritorSSE, bool) {
	f, ok := w.(http.Flusher)
	if !ok {
		return nil, false
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache, no-store")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	return &escritorSSE{w: w, f: f}, true
}

// Envia manda um evento: "event: <tipo>\ndata: <json>\n\n".
func (e *escritorSSE) Envia(tipo string, dados any) error {
	b, err := json.Marshal(dados)
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := fmt.Fprintf(e.w, "event: %s\ndata: %s\n\n", tipo, b); err != nil {
		return err
	}
	e.f.Flush()
	return nil
}

// PromptSistema monta o prompt de sistema: idioma + linguagem simples +
// preset + skills.
func PromptSistema(configs map[string]string, preset *brain.Preset, listaSkills []skills.Skill) string {
	var b strings.Builder
	b.WriteString(brain.PromptSistemaNoIdioma(configs["idioma"]))
	if configs["linguagem_simples"] == "1" {
		b.WriteString("\n\n# Linguagem Simples (ativada pela pessoa usuária)\nUse frases curtas, palavras do dia a dia e explique qualquer termo técnico.")
	}
	if preset != nil && preset.PromptSistema != "" {
		b.WriteString("\n\n# Preset: ")
		b.WriteString(preset.Nome)
		b.WriteString("\n")
		b.WriteString(preset.PromptSistema)
	}
	b.WriteString(skills.BlocoPrompt(listaSkills))
	return b.String()
}

// tituloDe cria um título curto a partir da primeira pergunta.
func tituloDe(texto string) string {
	texto = strings.Join(strings.Fields(texto), " ")
	if texto == "" {
		return "Nova conversa"
	}
	if utf8.RuneCountInString(texto) <= maxTituloConversa {
		return texto
	}
	r := []rune(texto)
	return strings.TrimSpace(string(r[:maxTituloConversa])) + "…"
}

// segredosDe junta todos os valores secretos para redigir mensagens de erro.
func segredosDe(configs map[string]string) []string {
	var out []string
	for k, v := range configs {
		if seguranca.ChaveSecreta(k) && v != "" {
			out = append(out, v)
		}
	}
	return out
}

// montaFerramentas decide quais ferramentas a IA pode usar nesta conversa.
func (s *Servidor) montaFerramentas(configs map[string]string) *ferramentas.Registro {
	reg := ferramentas.NovoRegistro()
	if configs["ferramentas_ativas"] == "0" {
		return reg
	}
	// No modo "Sempre no computador", a busca web fica desligada: a consulta
	// sairia da máquina. (Servidores MCP seguem a escolha da pessoa e pedem aprovação.)
	if configs["busca_web_ativa"] == "1" && brain.ModoDe(configs["roteamento_modo"]) != brain.ModoLocal {
		reg.Adiciona(ferramentas.Busca{Provedor: configs["busca_provedor"], SearxngURL: configs["searxng_url"]})
		reg.Adiciona(ferramentas.LerPagina{})
	}
	s.mcp.RegistraEm(reg)
	// ler_skill só faz sentido se já houver outras ferramentas (modelos
	// pequenos sem suporte a ferramentas não pagam o custo de uma tentativa).
	if !reg.Vazio() {
		reg.Adiciona(ferramentas.LerSkill{Carregador: s.skills})
	}
	return reg
}

func (s *Servidor) chatStream(w http.ResponseWriter, r *http.Request) {
	var req interfaces.RequisicaoChat
	if err := lerJSON(w, r, limiteCorpoChat, &req); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	// Só aceitamos papéis "user" e "assistant" vindos da UI: o prompt de
	// sistema e os resultados de ferramentas são montados aqui no core.
	msgs := make([]interfaces.Mensagem, 0, len(req.Mensagens))
	for _, m := range req.Mensagens {
		if m.Papel == "user" || m.Papel == "assistant" {
			msgs = append(msgs, interfaces.Mensagem{Papel: m.Papel, Conteudo: m.Conteudo})
		}
	}
	if len(msgs) == 0 || msgs[len(msgs)-1].Papel != "user" {
		responderErro(w, http.StatusBadRequest, errors.New("a última mensagem deve ser da pessoa usuária"))
		return
	}
	if len(msgs) > maxMensagensChat {
		msgs = msgs[len(msgs)-maxMensagensChat:]
	}
	pergunta := msgs[len(msgs)-1].Conteudo

	configs, err := s.storage.ListaConfigs()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}

	var preset *brain.Preset
	if req.PresetID != "" {
		p, err := s.storage.PegaPreset(req.PresetID)
		if err != nil {
			responderErro(w, http.StatusBadRequest, fmt.Errorf("preset não encontrado: %s", req.PresetID))
			return
		}
		preset = &p
		if req.Temperatura == 0 {
			req.Temperatura = p.Temperatura
		}
		if req.Provedor == "" {
			req.Provedor = p.Provedor
		}
	}

	// Conversa: usa a existente ou cria uma nova.
	conv := interfaces.Conversa{ID: req.ConversaID}
	if conv.ID != "" {
		conv, err = s.storage.PegaConversa(conv.ID)
		if err != nil {
			responderErro(w, http.StatusNotFound, err)
			return
		}
	} else {
		conv = interfaces.Conversa{ID: seguranca.GeraID(), Titulo: tituloDe(pergunta)}
		if err := s.storage.SalvaConversa(conv); err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
	}
	if _, err := s.storage.SalvaMensagem(conv.ID, interfaces.MensagemSalva{Papel: "user", Conteudo: pergunta}); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}

	sse, ok := novoEscritorSSE(w)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}
	_ = sse.Envia("conversa", map[string]string{"id": conv.ID, "titulo": conv.Titulo})

	ro := s.roteador.Load()
	if ro == nil || len(ro.Todos) == 0 {
		_ = sse.Envia("erro", map[string]string{"mensagem": msgSemProvedor})
		return
	}

	ativas := skills.AtivasDeTexto(configs["skills_ativas"])
	if preset != nil {
		for n := range skills.AtivasDeTexto(preset.Skills) {
			ativas[n] = true
		}
	}
	prompt := PromptSistema(configs, preset, s.skills.Lista(ativas))
	req.Mensagens = append([]interfaces.Mensagem{{Papel: "system", Conteudo: prompt}}, msgs...)

	var (
		resposta strings.Builder
		uso      interfaces.Uso
		provedor string
	)
	ctx := r.Context()
	obs := agente.Observador{
		Evento: func(ev interfaces.Evento) error {
			switch ev.Tipo {
			case interfaces.EventoDelta:
				resposta.WriteString(ev.Texto)
				return sse.Envia("delta", map[string]string{"texto": ev.Texto})
			case interfaces.EventoUso:
				if ev.Uso != nil {
					uso.Entrada += ev.Uso.Entrada
					uso.Saida += ev.Uso.Saida
					return sse.Envia("uso", uso)
				}
			case interfaces.EventoProvedor:
				provedor = ev.Texto
				return sse.Envia("provedor", map[string]any{"nome": ev.Texto, "local": s.provedorLocal(ro, ev.Texto)})
			case interfaces.EventoAviso:
				return sse.Envia("aviso", map[string]string{"texto": ev.Texto})
			}
			return nil
		},
		Ferramenta: func(st agente.StatusFerramenta) error {
			return sse.Envia("ferramenta", st)
		},
		Aprovar: func(ctx context.Context, f ferramentas.Ferramenta, ch interfaces.ChamadaFerramenta) (bool, error) {
			return s.pedeAprovacao(ctx, sse, f, ch)
		},
	}

	errExec := agente.Executa(ctx, ro, req, s.montaFerramentas(configs), obs)

	if resposta.Len() > 0 {
		_, _ = s.storage.SalvaMensagem(conv.ID, interfaces.MensagemSalva{
			Papel: "assistant", Conteudo: resposta.String(), Provedor: provedor,
			TokensEntrada: uso.Entrada, TokensSaida: uso.Saida,
		})
	}
	if errExec != nil {
		if ctx.Err() != nil {
			return // a pessoa clicou em "Parar": nada a enviar
		}
		_ = sse.Envia("erro", map[string]string{
			"mensagem": "Não consegui concluir a resposta. " + seguranca.Redige(errExec.Error(), segredosDe(configs)...),
		})
		return
	}
	_ = sse.Envia("fim", map[string]any{"conversa_id": conv.ID, "provedor": provedor, "uso": uso})
}

func (s *Servidor) provedorLocal(ro *brain.RoteadorTarefas, nome string) bool {
	if p := ro.Provedor(nome); p != nil {
		return brain.EhLocal(p)
	}
	return false
}

// pedeAprovacao envia o pedido para a UI e espera a resposta (ou o tempo esgotar).
func (s *Servidor) pedeAprovacao(ctx context.Context, sse *escritorSSE, f ferramentas.Ferramenta, ch interfaces.ChamadaFerramenta) (bool, error) {
	id := seguranca.GeraID()
	canal := make(chan bool, 1)
	s.aprovacoes.Store(id, canal)
	defer s.aprovacoes.Delete(id)

	args := ch.Argumentos
	if len(args) > maxArgsAprovacao {
		return false, fmt.Errorf("os dados da ferramenta são grandes demais para revisar (%d KB); por segurança, ela não foi usada", len(args)>>10)
	}
	if err := sse.Envia("aprovacao", map[string]any{
		"id":         id,
		"ferramenta": ch.Nome,
		"descricao":  f.Def().Descricao,
		"argumentos": args,
		"prazo":      int(tempoAprovacao.Seconds()),
	}); err != nil {
		return false, err
	}
	select {
	case ok := <-canal:
		return ok, nil
	case <-ctx.Done():
		return false, ctx.Err()
	case <-time.After(tempoAprovacao):
		return false, errors.New("tempo para aprovar esgotado")
	}
}

func (s *Servidor) responderAprovacao(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Aprovado bool `json:"aprovado"`
	}
	if err := lerJSON(w, r, 4<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	v, ok := s.aprovacoes.Load(r.PathValue("id"))
	if !ok {
		responderErro(w, http.StatusNotFound, errors.New("pedido de aprovação não encontrado ou expirado"))
		return
	}
	select {
	case v.(chan bool) <- body.Aprovado:
	default:
	}
	responderJSON(w, http.StatusOK, map[string]bool{"aprovado": body.Aprovado})
}
