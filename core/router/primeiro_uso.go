package router

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"cutiazinha/adapters/llm/ollama"
	"cutiazinha/core/brain"
	"cutiazinha/core/seguranca"
)

// Primeiro uso: procura um modelo local (Ollama/llama.cpp) e ajuda a
// baixar um modelo, para que o modo padrão "Sempre no computador" funcione
// sem a pessoa precisar abrir um terminal.
//
// As chamadas vão só para os endereços configurados pela própria pessoa
// (ou o padrão localhost). Não usamos o cliente anti-SSRF aqui de propósito:
// o objetivo é justamente falar com a própria máquina ou a rede de casa.

const (
	tempoSondagem    = 2 * time.Second
	tempoEstado      = 4 * time.Second // teto para todas as sondagens de uma chamada
	maxRespostaTags  = 1 << 20         // 1 MB
	chavePrimeiroUso = "primeiro_uso_concluido"
)

// nomeModeloValido aceita nomes como "llama3.2:3b" ou "hf.co/org/modelo:q4".
var nomeModeloValido = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,119}$`)

type modeloLocal struct {
	Nome    string `json:"nome"`
	Tamanho int64  `json:"tamanho"`
}

type estadoOllama struct {
	URL               string        `json:"url"`
	Rodando           bool          `json:"rodando"`
	Versao            string        `json:"versao,omitempty"`
	Modelos           []modeloLocal `json:"modelos"`
	ModeloConfigurado string        `json:"modelo_configurado"`
	ModeloPronto      bool          `json:"modelo_pronto"`
	Local             bool          `json:"local"`
}

type estadoLlamaCpp struct {
	URL     string `json:"url"`
	Rodando bool   `json:"rodando"`
}

type estadoLocal struct {
	Ollama    estadoOllama    `json:"ollama"`
	LlamaCpp  *estadoLlamaCpp `json:"llamacpp,omitempty"`
	Modo      string          `json:"modo"`
	Concluido bool            `json:"concluido"`
	Pronto    bool            `json:"pronto"`
}

// inatividadeDownload: se o Ollama ficar este tempo sem mandar nada, o
// download é encerrado (evita conexões presas para sempre).
var inatividadeDownload = 2 * time.Minute

var clienteLocal = &http.Client{
	// Proxy nil: pedidos para a rede de casa nunca saem por um proxy externo.
	Transport: &http.Transport{Proxy: nil, ResponseHeaderTimeout: 30 * time.Second},
	// Sem seguir redirecionamentos: um "Ollama" que redireciona não é Ollama.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func urlOllama(configs map[string]string) string {
	u := strings.TrimSuffix(strings.TrimSpace(configs["ollama_base_url"]), "/")
	if u == "" {
		u = ollama.URLPadrao
	}
	return u
}

func pegaJSON(ctx context.Context, url string, destino any) error {
	ctx, cancel := context.WithTimeout(ctx, tempoSondagem)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := clienteLocal.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	if destino == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxRespostaTags)).Decode(destino)
}

// sondaOllama pergunta ao Ollama a versão e os modelos instalados.
func sondaOllama(ctx context.Context, base, modelo string) estadoOllama {
	e := estadoOllama{URL: base, Modelos: []modeloLocal{}, ModeloConfigurado: modelo, Local: brain.URLLocal(base)}
	var v struct {
		Version string `json:"version"`
	}
	if err := pegaJSON(ctx, base+"/api/version", &v); err != nil {
		return e
	}
	e.Rodando = true
	e.Versao = v.Version
	var tags struct {
		Models []struct {
			Name       string `json:"name"`
			Size       int64  `json:"size"`
			RemoteHost string `json:"remote_host"`
		} `json:"models"`
	}
	if err := pegaJSON(ctx, base+"/api/tags", &tags); err == nil {
		for _, m := range tags.Models {
			// Modelos "-cloud" rodam no ollama.com: não servem ao modo local.
			if m.RemoteHost != "" || brain.ModeloNuvem(m.Name) {
				continue
			}
			e.Modelos = append(e.Modelos, modeloLocal{Nome: m.Name, Tamanho: m.Size})
			if mesmoModelo(m.Name, modelo) {
				e.ModeloPronto = true
			}
		}
	}
	return e
}

// mesmoModelo compara nomes do Ollama, em que "llama3" equivale a "llama3:latest".
func mesmoModelo(a, b string) bool {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		if s != "" && !strings.Contains(s, ":") {
			s += ":latest"
		}
		return s
	}
	return norm(a) != "" && norm(a) == norm(b)
}

func (s *Servidor) estadoLocal(w http.ResponseWriter, r *http.Request) {
	configs, err := s.storage.ListaConfigs()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	modelo := strings.TrimSpace(configs["modelo_local"])
	if modelo == "" {
		modelo = ollama.ModeloPadrao
	}
	ctx, cancel := context.WithTimeout(r.Context(), tempoEstado)
	defer cancel()
	out := estadoLocal{
		Ollama: sondaOllama(ctx, urlOllama(configs), modelo),
		Modo:   string(brain.ModoDe(configs["roteamento_modo"])),
	}
	if u := strings.TrimSuffix(strings.TrimSpace(configs["llamacpp_base_url"]), "/"); u != "" {
		out.LlamaCpp = &estadoLlamaCpp{URL: u, Rodando: pegaJSON(ctx, u+"/health", nil) == nil}
	}
	out.Pronto = (out.Ollama.Rodando && out.Ollama.ModeloPronto) || (out.LlamaCpp != nil && out.LlamaCpp.Rodando)
	// Quem já conversava antes desta tela existir não precisa vê-la.
	out.Concluido = configs[chavePrimeiroUso] == "1"
	if !out.Concluido {
		if convs, err := s.storage.ListaConversas(); err == nil && len(convs) > 0 {
			out.Concluido = true
		}
	}
	responderJSON(w, http.StatusOK, out)
}

// baixarModelo pede ao Ollama para baixar um modelo e repassa o progresso
// como SSE: "progresso" {status, completo, total}, depois "fim" ou "erro".
func (s *Servidor) baixarModelo(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Modelo string `json:"modelo"`
	}
	if err := lerJSON(w, r, 4<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	body.Modelo = strings.TrimSpace(body.Modelo)
	if !nomeModeloValido.MatchString(body.Modelo) || strings.Contains(body.Modelo, "..") {
		responderErro(w, http.StatusBadRequest, errors.New("não reconheci esse nome de modelo; escolha um da lista ou confira a grafia no site do Ollama"))
		return
	}
	if brain.ModeloNuvem(body.Modelo) {
		responderErro(w, http.StatusBadRequest, errors.New("este modelo roda na nuvem do Ollama, não no seu computador; escolha um modelo local"))
		return
	}
	// Um download por vez: evita encher o disco e prender conexões.
	if !s.baixando.CompareAndSwap(false, true) {
		responderErro(w, http.StatusConflict, errors.New("já há um download em andamento; espere ele terminar"))
		return
	}
	defer s.baixando.Store(false)
	configs, err := s.storage.ListaConfigs()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	base := urlOllama(configs)

	pedido, _ := json.Marshal(map[string]any{"model": body.Modelo, "stream": true})
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	vigia := time.AfterFunc(inatividadeDownload, cancel)
	defer vigia.Stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/pull", bytes.NewReader(pedido))
	if err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := clienteLocal.Do(req)
	if err != nil {
		responderErro(w, http.StatusBadGateway, errors.New("não encontrei o Ollama no endereço configurado; abra o Ollama e tente de novo"))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		responderErro(w, http.StatusBadGateway, fmt.Errorf("o Ollama não aceitou baixar este modelo (código %d); confira o nome e tente de novo", resp.StatusCode))
		return
	}

	sse, ok := novoEscritorSSE(w)
	if !ok {
		responderErro(w, http.StatusInternalServerError, errors.New("não consegui mostrar o progresso; atualize a página e tente de novo"))
		return
	}
	leitor := bufio.NewScanner(resp.Body)
	leitor.Buffer(make([]byte, 64<<10), 1<<20)
	for leitor.Scan() {
		vigia.Reset(inatividadeDownload)
		var linha struct {
			Status    string `json:"status"`
			Total     int64  `json:"total"`
			Completed int64  `json:"completed"`
			Error     string `json:"error"`
		}
		if json.Unmarshal(leitor.Bytes(), &linha) != nil {
			continue
		}
		if linha.Error != "" {
			_ = sse.Envia("erro", map[string]string{"mensagem": "O Ollama não conseguiu baixar o modelo: " + seguranca.CortaUTF8(linha.Error, 300)})
			return
		}
		// Números vindos do Ollama são saneados: nada negativo, nada além do total.
		total, completo := max(linha.Total, 0), max(linha.Completed, 0)
		if completo > total {
			completo = total
		}
		if err := sse.Envia("progresso", map[string]any{"status": seguranca.CortaUTF8(linha.Status, 120), "completo": completo, "total": total}); err != nil {
			return
		}
		if linha.Status == "success" {
			// O modelo baixado vira o modelo local, e o roteador é refeito.
			_ = s.storage.DefineConfig("modelo_local", body.Modelo)
			s.Recarrega(context.WithoutCancel(r.Context()))
			_ = sse.Envia("fim", map[string]string{"modelo": body.Modelo})
			return
		}
	}
	switch {
	case r.Context().Err() != nil:
		// A pessoa cancelou: nada a avisar.
	case ctx.Err() != nil:
		_ = sse.Envia("erro", map[string]string{"mensagem": "O Ollama ficou muito tempo sem responder. Confira se ele está aberto e tente de novo."})
	default:
		_ = sse.Envia("erro", map[string]string{"mensagem": "O download parou antes de terminar. Confira a internet e tente de novo."})
	}
}
