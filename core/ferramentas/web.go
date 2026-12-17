package ferramentas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

// Resultado de busca.
type Resultado struct {
	Titulo string `json:"titulo"`
	URL    string `json:"url"`
	Trecho string `json:"trecho"`
}

// Busca é a ferramenta busca_web. Sem chave de API:
//   - SearXNG (metabuscador livre; de preferência uma instância sua), ou
//   - DuckDuckGo (versão HTML).
type Busca struct {
	Provedor   string // "searxng" ou "duckduckgo"
	SearxngURL string
	Cliente    *http.Client
	// baseDDG permite trocar o endereço em testes.
	BaseDDG string
}

func (b Busca) Def() interfaces.DefFerramenta {
	return interfaces.DefFerramenta{
		Nome:       "busca_web",
		Descricao:  "Pesquisa na internet e devolve títulos, links e trechos. Use para fatos recentes ou que você não sabe.",
		Parametros: json.RawMessage(`{"type":"object","properties":{"consulta":{"type":"string","description":"o que pesquisar"}},"required":["consulta"]}`),
	}
}

// Sensivel: a pessoa já consentiu ao ligar a busca nas configurações.
func (b Busca) Sensivel() bool { return false }

func (b Busca) Executa(ctx context.Context, args json.RawMessage) (string, error) {
	var p struct {
		Consulta string `json:"consulta"`
	}
	if err := json.Unmarshal(args, &p); err != nil || strings.TrimSpace(p.Consulta) == "" {
		return "", errors.New("argumento 'consulta' ausente")
	}
	p.Consulta = seguranca.CortaUTF8(p.Consulta, 400)
	var res []Resultado
	var err error
	if b.Provedor == "searxng" {
		// Escolheu SearXNG: nunca cai em silêncio para outro buscador.
		if b.SearxngURL == "" {
			return "", errors.New("o SearXNG foi escolhido, mas falta o endereço dele nas Configurações")
		}
		res, err = b.searxng(ctx, p.Consulta)
	} else {
		res, err = b.duckduckgo(ctx, p.Consulta)
	}
	if err != nil {
		return "", err
	}
	if len(res) == 0 {
		return "Nenhum resultado encontrado.", nil
	}
	out, _ := json.Marshal(res)
	return string(out), nil
}

func (b Busca) cliente() *http.Client {
	if b.Cliente != nil {
		return b.Cliente
	}
	return &http.Client{Timeout: 20 * time.Second}
}

func (b Busca) searxng(ctx context.Context, q string) ([]Resultado, error) {
	u := strings.TrimSuffix(b.SearxngURL, "/") + "/search?format=json&q=" + url.QueryEscape(q)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := b.cliente().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SearXNG respondeu %d (o formato JSON está ativado na instância?)", resp.StatusCode)
	}
	var corpo struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&corpo); err != nil {
		return nil, err
	}
	var out []Resultado
	for _, r := range corpo.Results {
		if len(out) >= 8 {
			break
		}
		out = append(out, Resultado{Titulo: r.Title, URL: r.URL, Trecho: limita(r.Content, 300)})
	}
	return out, nil
}

var (
	reDDGLink   = regexp.MustCompile(`(?s)<a[^>]+class="result__a"[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	reDDGTrecho = regexp.MustCompile(`(?s)class="result__snippet"[^>]*>(.*?)</a>`)
	reTag       = regexp.MustCompile(`(?s)<[^>]*>`)
)

func (b Busca) duckduckgo(ctx context.Context, q string) ([]Resultado, error) {
	base := b.BaseDDG
	if base == "" {
		base = "https://html.duckduckgo.com/html/"
	}
	form := url.Values{"q": {q}, "kl": {"br-pt"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Cutiazinha)")
	resp, err := b.cliente().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	return InterpretaDDG(string(corpo)), nil
}

// InterpretaDDG extrai resultados da página HTML do DuckDuckGo.
func InterpretaDDG(pagina string) []Resultado {
	links := reDDGLink.FindAllStringSubmatch(pagina, 8)
	trechos := reDDGTrecho.FindAllStringSubmatch(pagina, 8)
	var out []Resultado
	for i, l := range links {
		destino := html.UnescapeString(l[1])
		if u, err := url.Parse(destino); err == nil {
			if real := u.Query().Get("uddg"); real != "" {
				destino = real
			} else if strings.HasPrefix(destino, "//") {
				destino = "https:" + destino
			}
		}
		r := Resultado{Titulo: textoLimpo(l[2]), URL: destino}
		if i < len(trechos) {
			r.Trecho = limita(textoLimpo(trechos[i][1]), 300)
		}
		out = append(out, r)
	}
	return out
}

// LerPagina é a ferramenta ler_pagina: baixa uma URL pública e devolve o texto.
// Protegida contra SSRF: não acessa a rede local nem localhost.
type LerPagina struct {
	Cliente *http.Client // padrão: seguranca.ClienteSeguro
	// PermitirInterno só para testes.
	PermitirInterno bool
}

func (l LerPagina) Def() interfaces.DefFerramenta {
	return interfaces.DefFerramenta{
		Nome:       "ler_pagina",
		Descricao:  "Lê o texto de uma página da web pública (http/https).",
		Parametros: json.RawMessage(`{"type":"object","properties":{"url":{"type":"string"}},"required":["url"]}`),
	}
}

// Sensivel: sim. Uma página ou um resultado de busca pode tentar induzir a IA
// a "ler" uma URL que carrega dados da conversa na query (exfiltração).
// Por isso, cada leitura de página pede autorização à pessoa.
func (LerPagina) Sensivel() bool { return true }

func (l LerPagina) Executa(ctx context.Context, args json.RawMessage) (string, error) {
	var p struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return "", errors.New("argumento 'url' ausente")
	}
	u, err := url.Parse(strings.TrimSpace(p.URL))
	if err != nil {
		return "", fmt.Errorf("URL inválida: %w", err)
	}
	if !l.PermitirInterno {
		if err := seguranca.ValidaURLPublica(u); err != nil {
			return "", err
		}
	}
	cli := l.Cliente
	if cli == nil {
		cli = seguranca.ClienteSeguro(20 * time.Second)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Cutiazinha)")
	resp, err := cli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("a página respondeu %d", resp.StatusCode)
	}
	tipo := resp.Header.Get("Content-Type")
	if tipo != "" && !strings.Contains(tipo, "text/") && !strings.Contains(tipo, "json") && !strings.Contains(tipo, "xml") {
		return "", fmt.Errorf("tipo de conteúdo não suportado: %s", tipo)
	}
	bruto, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	texto := string(bruto)
	if strings.Contains(tipo, "html") || strings.Contains(strings.ToLower(texto[:min(len(texto), 512)]), "<html") {
		texto = HTMLParaTexto(texto)
	}
	return limita(texto, 8000), nil
}

var (
	reScript  = regexp.MustCompile(`(?is)<(script|style|noscript|svg|head)[^>]*>.*?</(script|style|noscript|svg|head)>`)
	reBloco   = regexp.MustCompile(`(?i)</?(p|div|br|li|h[1-6]|tr|section|article)[^>]*>`)
	reEspacos = regexp.MustCompile(`[ \t]+`)
	reLinhas  = regexp.MustCompile(`\n{3,}`)
)

// HTMLParaTexto remove tags, scripts e estilos, mantendo quebras de parágrafo.
func HTMLParaTexto(h string) string {
	h = reScript.ReplaceAllString(h, " ")
	h = reBloco.ReplaceAllString(h, "\n")
	h = reTag.ReplaceAllString(h, " ")
	h = html.UnescapeString(h)
	h = reEspacos.ReplaceAllString(h, " ")
	linhas := strings.Split(h, "\n")
	for i := range linhas {
		linhas[i] = strings.TrimSpace(linhas[i])
	}
	return strings.TrimSpace(reLinhas.ReplaceAllString(strings.Join(linhas, "\n"), "\n\n"))
}

func textoLimpo(s string) string {
	return strings.TrimSpace(html.UnescapeString(reTag.ReplaceAllString(s, "")))
}

func limita(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
