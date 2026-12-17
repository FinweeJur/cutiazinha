// Package mcp conecta a Cutiazinha a servidores MCP (Model Context Protocol)
// usando o SDK oficial em Go (licença MIT).
//
// Segurança:
//   - Só roda comandos que a PRÓPRIA pessoa cadastrou; a IA nunca escolhe o comando.
//   - O processo recebe um ambiente mínimo (PATH, HOME) + as variáveis cadastradas,
//     e não herda as suas chaves de API.
//   - Toda ferramenta MCP pede aprovação, a menos que o servidor seja marcado "confiável".
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"cutiazinha/core/ferramentas"
	"cutiazinha/core/interfaces"
)

// Servidor é a configuração de um servidor MCP.
type Servidor struct {
	Nome      string            `json:"nome"`
	Tipo      string            `json:"tipo"` // "stdio" ou "http"
	Comando   string            `json:"comando,omitempty"`
	Args      []string          `json:"args,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	URL       string            `json:"url,omitempty"`
	Confiavel bool              `json:"confiavel"`
	Ativo     bool              `json:"ativo"`
}

// Sem "_" no nome do servidor: ele separa servidor e ferramenta em
// mcp_<servidor>_<ferramenta> e evita colisões como ("a","b_c") e ("a_b","c").
var reNome = regexp.MustCompile(`^[a-zA-Z0-9-]{1,32}$`)

// Valida confere os campos obrigatórios.
func (s Servidor) Valida() error {
	if !reNome.MatchString(s.Nome) {
		return errors.New("nome do servidor: use 1 a 32 letras, números, _ ou -")
	}
	switch s.Tipo {
	case "stdio":
		if strings.TrimSpace(s.Comando) == "" {
			return errors.New("informe o comando do servidor")
		}
	case "http":
		if !strings.HasPrefix(s.URL, "http://") && !strings.HasPrefix(s.URL, "https://") {
			return errors.New("URL do servidor deve começar com http:// ou https://")
		}
	default:
		return errors.New(`tipo deve ser "stdio" ou "http"`)
	}
	return nil
}

// Interpreta lê a lista de servidores (JSON guardado cifrado na config).
func Interpreta(js string) ([]Servidor, error) {
	if strings.TrimSpace(js) == "" {
		return nil, nil
	}
	var lista []Servidor
	if err := json.Unmarshal([]byte(js), &lista); err != nil {
		return nil, err
	}
	return lista, nil
}

// Gerenciador mantém as sessões MCP abertas.
type Gerenciador struct {
	mu          sync.Mutex
	sessoes     map[string]*sdk.ClientSession
	ferramentas []ferramentas.Ferramenta
	// Transporte permite injetar transportes em testes.
	Transporte func(Servidor) (sdk.Transport, error)
}

// NovoGerenciador cria um gerenciador vazio.
func NovoGerenciador() *Gerenciador {
	return &Gerenciador{sessoes: map[string]*sdk.ClientSession{}}
}

func (g *Gerenciador) transporte(s Servidor) (sdk.Transport, error) {
	if g.Transporte != nil {
		return g.Transporte(s)
	}
	switch s.Tipo {
	case "stdio":
		// Comando cadastrado pela própria pessoa usuária (nunca pela IA).
		cmd := exec.Command(s.Comando, s.Args...) // #nosec G204
		cmd.Env = ambienteMinimo(s.Env)
		return &sdk.CommandTransport{Command: cmd}, nil
	case "http":
		return &sdk.StreamableClientTransport{Endpoint: s.URL, DisableStandaloneSSE: true}, nil
	}
	return nil, fmt.Errorf("tipo desconhecido: %s", s.Tipo)
}

func ambienteMinimo(extra map[string]string) []string {
	env := []string{}
	for _, k := range []string{"PATH", "HOME", "USERPROFILE", "SYSTEMROOT", "TEMP", "TMP", "LANG"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}

func (g *Gerenciador) conecta(ctx context.Context, s Servidor) (*sdk.ClientSession, error) {
	t, err := g.transporte(s)
	if err != nil {
		return nil, err
	}
	cliente := sdk.NewClient(&sdk.Implementation{Name: "cutiazinha", Version: "0.2.0"}, nil)
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return cliente.Connect(ctx, t, nil)
}

// Testa conecta, lista as ferramentas e desconecta.
func (g *Gerenciador) Testa(ctx context.Context, s Servidor) ([]string, error) {
	if err := s.Valida(); err != nil {
		return nil, err
	}
	sessao, err := g.conecta(ctx, s)
	if err != nil {
		return nil, err
	}
	defer sessao.Close()
	res, err := sessao.ListTools(ctx, nil)
	if err != nil {
		return nil, err
	}
	nomes := make([]string, 0, len(res.Tools))
	for _, t := range res.Tools {
		nomes = append(nomes, t.Name)
	}
	return nomes, nil
}

// Aplica fecha as sessões antigas e abre as dos servidores ativos.
// Erros de um servidor não impedem os outros.
func (g *Gerenciador) Aplica(ctx context.Context, servidores []Servidor) []error {
	// Conecta fora do lock: o chat continua com as ferramentas antigas
	// enquanto as novas sobem; só então trocamos.
	novasSessoes := map[string]*sdk.ClientSession{}
	var novas []ferramentas.Ferramenta
	var erros []error
	for _, s := range servidores {
		if !s.Ativo {
			continue
		}
		if err := s.Valida(); err != nil {
			erros = append(erros, fmt.Errorf("%s: %w", s.Nome, err))
			continue
		}
		sessao, err := g.conecta(ctx, s)
		if err != nil {
			erros = append(erros, fmt.Errorf("%s: %w", s.Nome, err))
			continue
		}
		res, err := sessao.ListTools(ctx, nil)
		if err != nil {
			_ = sessao.Close()
			erros = append(erros, fmt.Errorf("%s: %w", s.Nome, err))
			continue
		}
		novasSessoes[s.Nome] = sessao
		for _, t := range res.Tools {
			novas = append(novas, &ferramentaMCP{
				sessao:    sessao,
				servidor:  s.Nome,
				nomeTool:  t.Name,
				descricao: t.Description,
				esquema:   t.InputSchema,
				confiavel: s.Confiavel,
			})
		}
	}
	g.Fecha()
	g.mu.Lock()
	g.sessoes = novasSessoes
	g.ferramentas = novas
	g.mu.Unlock()
	for _, e := range erros {
		log.Printf("mcp: %q", e.Error())
	}
	return erros
}

// RegistraEm adiciona as ferramentas MCP ao registro.
func (g *Gerenciador) RegistraEm(reg *ferramentas.Registro) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, f := range g.ferramentas {
		reg.Adiciona(f)
	}
}

// Fecha encerra todas as sessões.
func (g *Gerenciador) Fecha() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for nome, s := range g.sessoes {
		_ = s.Close()
		delete(g.sessoes, nome)
	}
	g.ferramentas = nil
}

type ferramentaMCP struct {
	sessao    *sdk.ClientSession
	servidor  string
	nomeTool  string
	descricao string
	esquema   any
	confiavel bool
}

var reInvalido = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// NomeFerramenta gera o nome exposto à IA: mcp_<servidor>_<ferramenta>.
func NomeFerramenta(servidor, ferramenta string) string {
	n := "mcp_" + servidor + "_" + reInvalido.ReplaceAllString(ferramenta, "_")
	if len(n) > 64 {
		n = n[:64]
	}
	return n
}

func (f *ferramentaMCP) Def() interfaces.DefFerramenta {
	esquema, err := json.Marshal(f.esquema)
	if err != nil || string(esquema) == "null" {
		esquema = []byte(`{"type":"object","properties":{}}`)
	}
	return interfaces.DefFerramenta{
		Nome:       NomeFerramenta(f.servidor, f.nomeTool),
		Descricao:  fmt.Sprintf("[MCP %s] %s", f.servidor, f.descricao),
		Parametros: esquema,
	}
}

func (f *ferramentaMCP) Sensivel() bool { return !f.confiavel }

func (f *ferramentaMCP) Executa(ctx context.Context, args json.RawMessage) (string, error) {
	var argumentos map[string]any
	if len(args) > 0 {
		if err := json.Unmarshal(args, &argumentos); err != nil {
			return "", err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	res, err := f.sessao.CallTool(ctx, &sdk.CallToolParams{Name: f.nomeTool, Arguments: argumentos})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(*sdk.TextContent); ok {
			b.WriteString(t.Text)
			b.WriteByte('\n')
		}
	}
	if b.Len() == 0 && res.StructuredContent != nil {
		js, _ := json.Marshal(res.StructuredContent)
		b.Write(js)
	}
	if res.IsError {
		return "", errors.New(strings.TrimSpace(b.String()))
	}
	return strings.TrimSpace(b.String()), nil
}
