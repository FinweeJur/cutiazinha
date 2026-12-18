package router

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"cutiazinha/core/seguranca"
)

// chavesPermitidas: só estas configs podem ser gravadas pela API.
// (Evita que alguém grave chaves arbitrárias, como "mcp_servidores", por aqui.)
var chavesPermitidas = map[string]func(string) error{
	"idioma":                 umDe("pt-BR", "es"),
	"roteamento_modo":        umDe("auto", "local", "remoto"),
	"provedor_local":         nil,
	"provedor_remoto":        nil,
	"deepseek_api_key":       nil,
	"maritaca_api_key":       nil,
	"generico_api_key":       nil,
	"generico_nome":          nil,
	"ollama_base_url":        urlHTTP,
	"llamacpp_base_url":      urlHTTP,
	"generico_base_url":      urlHTTP,
	"searxng_url":            urlHTTP,
	"whisper_url":            urlHTTP,
	"modelo_local":           nil,
	"modelo_remoto":          nil,
	"modelo_llamacpp":        nil,
	"modelo_generico":        nil,
	"cadeia_fallback":        nil,
	"fallback_ativo":         umDe("0", "1"),
	"criptografar_historico": umDe("0", "1"),
	"linguagem_simples":      umDe("0", "1"),
	"busca_web_ativa":        umDe("0", "1"),
	"busca_provedor":         umDe("duckduckgo", "searxng"),
	"ferramentas_ativas":     umDe("0", "1"),
	"skills_ativas":          nil,
	"vlibras_ativo":          umDe("0", "1"),
	"primeiro_uso_concluido": umDe("0", "1"),
}

func umDe(opcoes ...string) func(string) error {
	return func(v string) error {
		if v == "" {
			return nil
		}
		for _, o := range opcoes {
			if v == o {
				return nil
			}
		}
		return fmt.Errorf("valor %q inválido (use: %s)", v, strings.Join(opcoes, ", "))
	}
}

func urlHTTP(v string) error {
	if v == "" {
		return nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL inválida: %q (precisa começar com http:// ou https://)", v)
	}
	if u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return errors.New("use só o endereço, sem ? ou # (ex.: http://localhost:11434)")
	}
	if u.User != nil {
		return errors.New("não coloque usuário/senha dentro da URL")
	}
	return nil
}

// validaChaveConfig confere se a chave pode ser gravada e se o valor é válido.
func validaChaveConfig(chave, valor string) error {
	if len(valor) > 4096 {
		return fmt.Errorf("valor de %q grande demais", chave)
	}
	if strings.HasPrefix(chave, "a11y_") && len(chave) <= 40 {
		return nil // preferências de acessibilidade
	}
	valida, ok := chavesPermitidas[chave]
	if !ok {
		return fmt.Errorf("configuração desconhecida: %q", chave)
	}
	if valida != nil {
		return valida(valor)
	}
	return nil
}

// listarConfig devolve as configs com os segredos MASCARADOS.
func (s *Servidor) listarConfig(w http.ResponseWriter, r *http.Request) {
	configs, err := s.storage.ListaConfigs()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	out := make(map[string]string, len(configs))
	for k, v := range configs {
		if k == "mcp_servidores" {
			continue // tem rota própria
		}
		if seguranca.ChaveSecreta(k) {
			out[k] = seguranca.Mascara(v)
			continue
		}
		out[k] = v
	}
	responderJSON(w, http.StatusOK, out)
}

func (s *Servidor) salvarConfig(w http.ResponseWriter, r *http.Request) {
	var body map[string]string
	if err := lerJSON(w, r, 256<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	// Valida tudo antes de gravar qualquer coisa.
	for chave, valor := range body {
		if err := validaChaveConfig(chave, strings.TrimSpace(valor)); err != nil {
			responderErro(w, http.StatusBadRequest, err)
			return
		}
	}
	// Trocar o endereço de um servidor que tem chave sem mandar a chave de
	// novo apaga a chave salva: assim ninguém desvia uma chave mascarada
	// para outro servidor só mudando a URL.
	for urlChave, chaveSecreta := range map[string]string{"generico_base_url": "generico_api_key"} {
		novaURL, mudouURL := body[urlChave]
		novaChave, mandouChave := body[chaveSecreta]
		if !mudouURL || (mandouChave && !seguranca.EMascara(novaChave)) {
			continue
		}
		if atual, _ := s.storage.PegaConfig(urlChave); atual != strings.TrimSpace(novaURL) {
			body[chaveSecreta] = ""
		}
	}
	for chave, valor := range body {
		if seguranca.ChaveSecreta(chave) && seguranca.EMascara(valor) {
			continue // a UI devolveu a máscara: segredo não mudou
		}
		if err := s.storage.DefineConfig(chave, strings.TrimSpace(valor)); err != nil {
			responderErro(w, http.StatusInternalServerError, err)
			return
		}
	}
	s.Recarrega(context.WithoutCancel(r.Context()))
	responderJSON(w, http.StatusOK, map[string]string{"status": "salvo"})
}

func (s *Servidor) removerConfig(w http.ResponseWriter, r *http.Request) {
	chave := r.PathValue("chave")
	if err := validaChaveConfig(chave, ""); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	if err := s.storage.DefineConfig(chave, ""); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	s.Recarrega(context.WithoutCancel(r.Context()))
	responderJSON(w, http.StatusOK, map[string]string{"status": "removido"})
}
