package router

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"cutiazinha/adapters/stt/whispercpp"
	"cutiazinha/core/brain"
	"cutiazinha/core/mcp"
	"cutiazinha/core/multimodal"
	"cutiazinha/core/seguranca"
	"cutiazinha/core/skills"
)

// --- presets ----------------------------------------------------------------

func (s *Servidor) listarPresets(w http.ResponseWriter, r *http.Request) {
	lista, err := s.storage.ListaPresets()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, lista)
}

func (s *Servidor) salvarPreset(w http.ResponseWriter, r *http.Request) {
	var p brain.Preset
	if err := lerJSON(w, r, 64<<10, &p); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	if p.ID == "" {
		p.ID = "usr-" + seguranca.GeraID()[:12]
	}
	p.Embutido = false
	if err := s.storage.SalvaPreset(p); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	responderJSON(w, http.StatusOK, p)
}

func (s *Servidor) apagarPreset(w http.ResponseWriter, r *http.Request) {
	if err := s.storage.ApagaPreset(r.PathValue("id")); err != nil {
		responderErro(w, http.StatusNotFound, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]string{"status": "apagado"})
}

// --- skills -----------------------------------------------------------------

func (s *Servidor) ativas() map[string]bool {
	v, _ := s.storage.PegaConfig("skills_ativas")
	return skills.AtivasDeTexto(v)
}

func (s *Servidor) listarSkills(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, s.skills.Lista(s.ativas()))
}

func (s *Servidor) ativarSkill(w http.ResponseWriter, r *http.Request) {
	nome := r.PathValue("nome")
	if _, ok := s.skills.Pega(nome); !ok {
		responderErro(w, http.StatusNotFound, fmt.Errorf("skill %q não encontrada", nome))
		return
	}
	var body struct {
		Ativa bool `json:"ativa"`
	}
	if err := lerJSON(w, r, 4<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	ativas := s.ativas()
	ativas[nome] = body.Ativa
	if err := s.storage.DefineConfig("skills_ativas", skills.TextoDeAtivas(ativas)); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{"nome": nome, "ativa": body.Ativa})
}

// --- MCP --------------------------------------------------------------------

func (s *Servidor) servidoresMCP() ([]mcp.Servidor, error) {
	v, err := s.storage.PegaConfig("mcp_servidores")
	if err != nil {
		return nil, nil // ainda não há servidores
	}
	return mcp.Interpreta(v)
}

func (s *Servidor) gravaServidoresMCP(lista []mcp.Servidor) error {
	if lista == nil {
		lista = []mcp.Servidor{}
	}
	js, err := jsonTexto(lista)
	if err != nil {
		return err
	}
	return s.storage.DefineConfig("mcp_servidores", js)
}

// mascaraMCP esconde os valores das variáveis de ambiente (podem ser tokens).
func mascaraMCP(lista []mcp.Servidor) []mcp.Servidor {
	out := make([]mcp.Servidor, len(lista))
	for i, sv := range lista {
		out[i] = sv
		if len(sv.Env) > 0 {
			out[i].Env = map[string]string{}
			for k, v := range sv.Env {
				out[i].Env[k] = seguranca.Mascara(v)
			}
		}
	}
	return out
}

func (s *Servidor) listarMCP(w http.ResponseWriter, r *http.Request) {
	lista, err := s.servidoresMCP()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, mascaraMCP(lista))
}

func (s *Servidor) salvarMCP(w http.ResponseWriter, r *http.Request) {
	var novo mcp.Servidor
	if err := lerJSON(w, r, 64<<10, &novo); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	if err := novo.Valida(); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	lista, err := s.servidoresMCP()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	substituido := false
	for i, sv := range lista {
		if sv.Nome == novo.Nome {
			// Valores mascarados = não mudaram.
			for k, v := range novo.Env {
				if seguranca.EMascara(v) {
					novo.Env[k] = sv.Env[k]
				}
			}
			lista[i] = novo
			substituido = true
		}
	}
	if !substituido {
		if len(lista) >= 20 {
			responderErro(w, http.StatusBadRequest, errors.New("limite de 20 servidores MCP"))
			return
		}
		lista = append(lista, novo)
	}
	if err := s.gravaServidoresMCP(lista); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	go s.RecarregaMCP(context.Background())
	responderJSON(w, http.StatusOK, mascaraMCP([]mcp.Servidor{novo})[0])
}

func (s *Servidor) apagarMCP(w http.ResponseWriter, r *http.Request) {
	nome := r.PathValue("nome")
	lista, err := s.servidoresMCP()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	nova := lista[:0]
	for _, sv := range lista {
		if sv.Nome != nome {
			nova = append(nova, sv)
		}
	}
	if len(nova) == len(lista) {
		responderErro(w, http.StatusNotFound, brain.ErrNaoEncontrado)
		return
	}
	if err := s.gravaServidoresMCP(nova); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	go s.RecarregaMCP(context.Background())
	responderJSON(w, http.StatusOK, map[string]string{"status": "apagado"})
}

func (s *Servidor) testarMCP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Nome string `json:"nome"`
	}
	if err := lerJSON(w, r, 4<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	lista, _ := s.servidoresMCP()
	for _, sv := range lista {
		if sv.Nome == body.Nome {
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
			defer cancel()
			nomes, err := s.mcp.Testa(ctx, sv)
			if err != nil {
				responderErro(w, http.StatusBadGateway, fmt.Errorf("não consegui conectar: %w", err))
				return
			}
			responderJSON(w, http.StatusOK, map[string]any{"ferramentas": nomes})
			return
		}
	}
	responderErro(w, http.StatusNotFound, brain.ErrNaoEncontrado)
}

// --- sugestões e provedores -------------------------------------------------

func (s *Servidor) sugestoes(w http.ResponseWriter, r *http.Request) {
	idioma := r.URL.Query().Get("idioma")
	if idioma == "" {
		idioma = "pt-BR"
	}
	responderJSON(w, http.StatusOK, brain.SugestoesPorIdioma(idioma))
}

func (s *Servidor) providers(w http.ResponseWriter, r *http.Request) {
	type info struct {
		Nome      string `json:"nome"`
		Tipo      string `json:"tipo"`
		Principal bool   `json:"principal"`
	}
	out := []info{}
	ro := s.roteador.Load()
	if ro != nil {
		for _, p := range ro.Todos {
			tipo := "remoto"
			if brain.EhLocal(p) {
				tipo = "local"
			}
			out = append(out, info{Nome: p.Nome(), Tipo: tipo, Principal: p == ro.Local || p == ro.Remoto})
		}
	}
	responderJSON(w, http.StatusOK, out)
}

// --- upload e transcrição ---------------------------------------------------

const limiteUpload = 25 << 20 // 25 MB

// tipoReal descobre o tipo pelo conteúdo (não confia no que o navegador diz).
func tipoReal(cab []byte, nome string) string {
	t := http.DetectContentType(cab)
	switch {
	case strings.HasPrefix(t, "image/"), t == "application/pdf",
		strings.HasPrefix(t, "audio/"), t == "video/webm", t == "application/ogg":
		return t
	}
	// webm/ogg de áudio às vezes não são reconhecidos.
	n := strings.ToLower(nome)
	if bytes.HasPrefix(cab, []byte{0x1A, 0x45, 0xDF, 0xA3}) && (strings.HasSuffix(n, ".webm") || strings.HasSuffix(n, ".weba")) {
		return "audio/webm"
	}
	return t
}

func (s *Servidor) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, limiteUpload+1<<20)
	// O corpo já está limitado pelo MaxBytesReader acima.
	if err := r.ParseMultipartForm(8 << 20); err != nil { // #nosec G120
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("arquivo")
	if err != nil {
		responderErro(w, http.StatusBadRequest, errors.New("envie o arquivo no campo 'arquivo'"))
		return
	}
	defer file.Close()

	leitor := bufio.NewReader(file)
	cab, _ := leitor.Peek(512)
	tipo := tipoReal(cab, header.Filename)
	nome := nomeSeguro(header.Filename)

	resposta := map[string]string{"nome": nome, "tipo": tipo}
	switch {
	case strings.HasPrefix(tipo, "image/"):
		var buf bytes.Buffer
		ct, err := multimodal.ProcessaImagem(leitor, &buf, 1024)
		if err != nil {
			responderErro(w, http.StatusBadRequest, fmt.Errorf("não consegui abrir a imagem: %w", err))
			return
		}
		resposta["preview"] = fmt.Sprintf("imagem processada (%s, %d KB)", ct, buf.Len()/1024)
	case tipo == "application/pdf":
		var buf bytes.Buffer
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		if err := multimodal.ExtraiTextoPDFContexto(ctx, leitor, &buf, 2000); err != nil {
			responderErro(w, http.StatusBadRequest, fmt.Errorf("não consegui ler o PDF: %w", err))
			return
		}
		texto := buf.String()
		if utf8.RuneCountInString(texto) > 20000 {
			texto = string([]rune(texto)[:20000]) + "…"
		}
		resposta["texto"] = texto
		resposta["preview"] = fmt.Sprintf("PDF lido (%d caracteres de texto)", utf8.RuneCountInString(texto))
	case strings.HasPrefix(tipo, "audio/"), tipo == "video/webm", tipo == "application/ogg":
		texto, err := s.transcreveLeitor(r.Context(), leitor, nome)
		if err != nil {
			resposta["preview"] = "áudio recebido (transcrição indisponível: " + err.Error() + ")"
		} else {
			resposta["texto"] = texto
			resposta["preview"] = "áudio transcrito"
		}
	default:
		responderErro(w, http.StatusUnsupportedMediaType, fmt.Errorf("tipo de arquivo não suportado: %s. Envie imagem, PDF ou áudio", tipo))
		return
	}
	responderJSON(w, http.StatusOK, resposta)
}

// ErrSemSTT indica que não há servidor de transcrição configurado.
var ErrSemSTT = errors.New("a transcrição de voz não está configurada. Instale o whisper.cpp (livre e local) e informe a URL nas Configurações")

func (s *Servidor) transcreveLeitor(ctx context.Context, origem io.Reader, nome string) (string, error) {
	url, _ := s.storage.PegaConfig("whisper_url")
	if url == "" {
		return "", ErrSemSTT
	}
	idioma, _ := s.storage.PegaConfig("idioma")
	return whispercpp.Novo(url).Transcrever(ctx, origem, nome, idioma)
}

func (s *Servidor) transcrever(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, limiteUpload+1<<20)
	// O corpo já está limitado pelo MaxBytesReader acima.
	if err := r.ParseMultipartForm(8 << 20); err != nil { // #nosec G120
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("audio")
	if err != nil {
		responderErro(w, http.StatusBadRequest, errors.New("envie o áudio no campo 'audio'"))
		return
	}
	defer file.Close()
	texto, err := s.transcreveLeitor(r.Context(), file, nomeSeguro(header.Filename))
	if errors.Is(err, ErrSemSTT) {
		responderErro(w, http.StatusServiceUnavailable, err)
		return
	}
	if err != nil {
		responderErro(w, http.StatusBadGateway, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]string{"texto": texto})
}

// nomeSeguro remove caminhos e caracteres de controle do nome do arquivo.
func nomeSeguro(nome string) string {
	if i := strings.LastIndexAny(nome, `/\`); i >= 0 {
		nome = nome[i+1:]
	}
	nome = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, nome)
	if nome == "" {
		nome = "arquivo"
	}
	if utf8.RuneCountInString(nome) > 120 {
		nome = string([]rune(nome)[:120])
	}
	return nome
}
