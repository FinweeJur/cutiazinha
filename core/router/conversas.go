package router

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

func (s *Servidor) listarConversas(w http.ResponseWriter, r *http.Request) {
	lista, err := s.storage.ListaConversas()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, lista)
}

func (s *Servidor) criarConversa(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Titulo string `json:"titulo"`
	}
	if err := lerJSON(w, r, 8<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	c := interfaces.Conversa{ID: seguranca.GeraID(), Titulo: tituloDe(body.Titulo)}
	if err := s.storage.SalvaConversa(c); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	c, _ = s.storage.PegaConversa(c.ID)
	responderJSON(w, http.StatusCreated, c)
}

// conversaComUso é a conversa com o total de tokens (o "/context").
type conversaComUso struct {
	interfaces.Conversa
	TokensEntrada int `json:"tokensEntrada"`
	TokensSaida   int `json:"tokensSaida"`
	Mensagens     int `json:"mensagens"`
}

func (s *Servidor) pegarConversa(w http.ResponseWriter, r *http.Request) {
	c, err := s.storage.PegaConversa(r.PathValue("id"))
	if err != nil {
		responderErro(w, http.StatusNotFound, err)
		return
	}
	msgs, err := s.storage.ListaMensagens(c.ID)
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	out := conversaComUso{Conversa: c, Mensagens: len(msgs)}
	for _, m := range msgs {
		out.TokensEntrada += m.TokensEntrada
		out.TokensSaida += m.TokensSaida
	}
	responderJSON(w, http.StatusOK, out)
}

func (s *Servidor) renomearConversa(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Titulo string `json:"titulo"`
	}
	if err := lerJSON(w, r, 8<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	if len([]rune(body.Titulo)) > 200 {
		responderErro(w, http.StatusBadRequest, errors.New("título longo demais (máximo 200 caracteres)"))
		return
	}
	if err := s.storage.RenomeiaConversa(r.PathValue("id"), body.Titulo); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, brain.ErrNaoEncontrado) {
			status = http.StatusNotFound
		}
		responderErro(w, status, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]string{"status": "renomeada"})
}

func (s *Servidor) apagarConversa(w http.ResponseWriter, r *http.Request) {
	if err := s.storage.ApagaConversa(r.PathValue("id")); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]string{"status": "apagada"})
}

func (s *Servidor) listarMensagens(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.storage.PegaConversa(id); err != nil {
		responderErro(w, http.StatusNotFound, err)
		return
	}
	msgs, err := s.storage.ListaMensagens(id)
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, msgs)
}

// --- exportar / importar ----------------------------------------------------

type conversaExportada struct {
	interfaces.Conversa
	Mensagens []interfaces.MensagemSalva `json:"mensagens"`
}

type pacoteExportacao struct {
	Versao      int                 `json:"versao"`
	App         string              `json:"app"`
	ExportadoEm int64               `json:"exportadoEm"`
	Conversas   []conversaExportada `json:"conversas"`
}

// exportar devolve todas as conversas em JSON. Com "senha", o arquivo sai
// cifrado (AES-256-GCM com chave derivada por Argon2id).
func (s *Servidor) exportar(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Senha string `json:"senha"`
	}
	if err := lerJSON(w, r, 8<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	convs, err := s.storage.ListaConversas()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	pacote := pacoteExportacao{Versao: 1, App: "cutiazinha", ExportadoEm: time.Now().Unix()}
	for _, c := range convs {
		msgs, err := s.storage.ListaMensagens(c.ID)
		if err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
		pacote.Conversas = append(pacote.Conversas, conversaExportada{Conversa: c, Mensagens: msgs})
	}
	w.Header().Set("Content-Disposition", `attachment; filename="cutiazinha-conversas.json"`)
	if body.Senha == "" {
		responderJSON(w, http.StatusOK, pacote)
		return
	}
	if len(body.Senha) < 8 {
		responderErro(w, http.StatusBadRequest, errors.New("use uma senha com pelo menos 8 caracteres"))
		return
	}
	bruto, _ := json.Marshal(pacote)
	cifrado, err := seguranca.CifrarComSenha(bruto, body.Senha)
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{"versao": 1, "app": "cutiazinha", "cifrado": cifrado})
}

func (s *Servidor) importar(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Cifrado   string              `json:"cifrado"`
		Senha     string              `json:"senha"`
		Conversas []conversaExportada `json:"conversas"`
	}
	if err := lerJSON(w, r, 50<<20, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	conversas := body.Conversas
	if body.Cifrado != "" {
		bruto, err := seguranca.DecifrarComSenha(body.Cifrado, body.Senha)
		if err != nil {
			responderErro(w, http.StatusBadRequest, errors.New("senha incorreta ou arquivo danificado"))
			return
		}
		var p pacoteExportacao
		if err := json.Unmarshal(bruto, &p); err != nil {
			responderErro(w, http.StatusBadRequest, err)
			return
		}
		conversas = p.Conversas
	}
	importadas, ignoradas := 0, 0
	for _, c := range conversas {
		if c.ID == "" || len(c.ID) > 64 {
			c.ID = seguranca.GeraID()
		}
		if _, err := s.storage.PegaConversa(c.ID); err == nil {
			ignoradas++ // já existe: não duplica
			continue
		}
		if c.Titulo == "" {
			c.Titulo = "Conversa importada"
		}
		if err := s.storage.SalvaConversa(c.Conversa); err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
		for _, m := range c.Mensagens {
			if m.Papel != "user" && m.Papel != "assistant" {
				continue
			}
			m.ID = 0
			if _, err := s.storage.SalvaMensagem(c.ID, m); err != nil {
				responderErro(w, http.StatusInternalServerError, err)
				return
			}
		}
		importadas++
	}
	responderJSON(w, http.StatusOK, map[string]int{"importadas": importadas, "ignoradas": ignoradas})
}
