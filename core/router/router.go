package router

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/multimodal"
)

// Servidor agrupa as dependências do roteador.
type Servidor struct {
	storage  interfaces.IStorage
	roteador *brain.RoteadorTarefas
}

// NovoServidor cria o roteador com as dependências injetadas.
func NovoServidor(storage interfaces.IStorage, roteador *brain.RoteadorTarefas) *Servidor {
	return &Servidor{storage: storage, roteador: roteador}
}

// Rotas registra todas as rotas no mux padrão.
func (s *Servidor) Rotas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/config", s.configHandler)
	mux.HandleFunc("/api/config/", s.configHandler)
	mux.HandleFunc("/api/chat/stream", s.chatStream)
	mux.HandleFunc("/api/sugestoes", s.sugestoes)
	mux.HandleFunc("/api/upload", s.upload)
	mux.HandleFunc("/api/providers", s.providers)
	return mux
}

func (s *Servidor) health(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Servidor) configHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listarConfig(w, r)
	case http.MethodPost:
		s.salvarConfig(w, r)
	case http.MethodDelete:
		s.removerConfig(w, r)
	default:
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
	}
}

func (s *Servidor) listarConfig(w http.ResponseWriter, r *http.Request) {
	configs, err := s.storage.ListaConfigs()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, configs)
}

func (s *Servidor) salvarConfig(w http.ResponseWriter, r *http.Request) {
	var body map[string]string
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	for chave, valor := range body {
		if err := s.storage.DefineConfig(chave, valor); err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
	}
	responderJSON(w, http.StatusOK, map[string]string{"status": "salvo"})
}

func (s *Servidor) removerConfig(w http.ResponseWriter, r *http.Request) {
	chave := r.URL.Path[len("/api/config/"):]
	if chave == "" {
		http.Error(w, "chave ausente", http.StatusBadRequest)
		return
	}
	if err := s.storage.DefineConfig(chave, ""); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]string{"status": "removido"})
}

func (s *Servidor) chatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req interfaces.RequisicaoChat
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}

	if s.roteador == nil {
		fmt.Fprintf(w, "event: erro\ndata: %s\n\n", "nenhum provedor LLM configurado")
		flusher.Flush()
		return
	}

	// Adiciona system prompt no idioma configurado, se ainda não existir.
	if len(req.Mensagens) == 0 || req.Mensagens[0].Papel != "system" {
		idioma := "pt-BR"
		if cfg, err := s.storage.PegaConfig("idioma"); err == nil {
			idioma = cfg
		}
		req.Mensagens = append([]interfaces.Mensagem{{
			Papel:    "system",
			Conteudo: brain.PromptSistemaNoIdioma(idioma),
		}}, req.Mensagens...)
	}

	ctx := r.Context()
	err := s.roteador.CompletaStream(ctx, req, func(delta string, done bool) error {
		if done {
			fmt.Fprint(w, "event: fim\ndata: [DONE]\n\n")
		} else {
			fmt.Fprintf(w, "event: delta\ndata: %s\n\n", delta)
		}
		flusher.Flush()
		return nil
	})

	if err != nil {
		fmt.Fprintf(w, "event: erro\ndata: %s\n\n", err.Error())
		flusher.Flush()
	}
}

func (s *Servidor) sugestoes(w http.ResponseWriter, r *http.Request) {
	idioma := r.URL.Query().Get("idioma")
	if idioma == "" {
		idioma = "pt-BR"
	}
	responderJSON(w, http.StatusOK, brain.SugestoesPorIdioma(idioma))
}

func (s *Servidor) upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(32 << 20) // 32 MB em memória/disco temporário
	file, header, err := r.FormFile("arquivo")
	if err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	defer file.Close()

	tipo := header.Header.Get("Content-Type")
	nome := header.Filename

	var preview string
	switch {
	case strings.HasPrefix(tipo, "image/"):
		var buf bytes.Buffer
		contentType, err := multimodal.ProcessaImagem(file, &buf, 1024)
		if err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
		preview = fmt.Sprintf("imagem processada (%s, %d bytes)", contentType, buf.Len())
	case tipo == "application/pdf" || strings.HasSuffix(nome, ".pdf"):
		var buf bytes.Buffer
		if err := multimodal.ExtraiTextoPDFStream(file, &buf, 2000); err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
		preview = fmt.Sprintf("pdf processado (%d bytes de texto)", buf.Len())
	case strings.HasPrefix(tipo, "audio/"):
		var buf bytes.Buffer
		formato, err := multimodal.ProcessaAudio(file, &buf, nome)
		if err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
		preview = fmt.Sprintf("audio processado (%s, %d bytes)", formato, buf.Len())
	default:
		responderErro(w, http.StatusBadRequest, fmt.Errorf("tipo não suportado: %s", tipo))
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"nome":    nome,
		"tipo":    tipo,
		"preview": preview,
	})
}

func (s *Servidor) providers(w http.ResponseWriter, r *http.Request) {
	providers := []map[string]string{}
	if s.roteador != nil {
		if s.roteador.Local != nil {
			providers = append(providers, map[string]string{
				"nome":  s.roteador.Local.Nome(),
				"tipo":  "local",
				"ativo": "true",
			})
		}
		if s.roteador.Remoto != nil {
			providers = append(providers, map[string]string{
				"nome":  s.roteador.Remoto.Nome(),
				"tipo":  "remoto",
				"ativo": "true",
			})
		}
	}
	responderJSON(w, http.StatusOK, providers)
}

func responderJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func responderErro(w http.ResponseWriter, status int, err error) {
	responderJSON(w, status, map[string]string{"erro": err.Error()})
}

// Inicia inicia o servidor HTTP.
func (s *Servidor) Inicia(endereco string) error {
	return http.ListenAndServe(endereco, s.Rotas())
}

// SSEEventoDeTeste envia um evento SSE de teste com delay.
func SSEEventoDeTeste(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher := w.(http.Flusher)
	for i := 0; i < 3; i++ {
		fmt.Fprintf(w, "event: teste\ndata: ping %d\n\n", i+1)
		flusher.Flush()
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Fprint(w, "event: fim\ndata: [DONE]\n\n")
	flusher.Flush()
}


