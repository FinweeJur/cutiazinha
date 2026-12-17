package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"cutiazinha/core/ferramentas"
)

type entrada struct {
	Texto string `json:"texto"`
}

// servidorDeTeste sobe um servidor MCP em memória com a ferramenta "eco".
func gerenciadorComServidor(t *testing.T) *Gerenciador {
	t.Helper()
	g := NovoGerenciador()
	g.Transporte = func(Servidor) (sdk.Transport, error) {
		cliT, srvT := sdk.NewInMemoryTransports()
		srv := sdk.NewServer(&sdk.Implementation{Name: "teste", Version: "1"}, nil)
		sdk.AddTool(srv, &sdk.Tool{Name: "eco", Description: "repete o texto"},
			func(ctx context.Context, req *sdk.CallToolRequest, in entrada) (*sdk.CallToolResult, any, error) {
				return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "eco: " + in.Texto}}}, nil, nil
			})
		if _, err := srv.Connect(context.Background(), srvT, nil); err != nil {
			return nil, err
		}
		return cliT, nil
	}
	return g
}

func TestValida(t *testing.T) {
	casos := []Servidor{
		{Nome: "", Tipo: "stdio", Comando: "x"},
		{Nome: "a b", Tipo: "stdio", Comando: "x"},
		{Nome: "ok", Tipo: "stdio"},
		{Nome: "ok", Tipo: "http", URL: "ftp://x"},
		{Nome: "ok", Tipo: "outro"},
	}
	for _, c := range casos {
		if c.Valida() == nil {
			t.Errorf("deveria ser inválido: %+v", c)
		}
	}
	if (Servidor{Nome: "ok", Tipo: "http", URL: "http://localhost:3000/mcp"}).Valida() != nil {
		t.Error("http válido recusado")
	}
}

func TestFerramentaMCPEmMemoria(t *testing.T) {
	g := gerenciadorComServidor(t)
	defer g.Fecha()
	nomes, err := g.Testa(context.Background(), Servidor{Nome: "t", Tipo: "stdio", Comando: "x"})
	if err != nil || len(nomes) != 1 || nomes[0] != "eco" {
		t.Fatalf("testa: %v %v", nomes, err)
	}
	if erros := g.Aplica(context.Background(), []Servidor{
		{Nome: "t", Tipo: "stdio", Comando: "x", Ativo: true},
		{Nome: "inativo", Tipo: "stdio", Comando: "x", Ativo: false},
	}); len(erros) != 0 {
		t.Fatal(erros)
	}
	reg := ferramentas.NovoRegistro()
	g.RegistraEm(reg)
	f, ok := reg.Pega("mcp_t_eco")
	if !ok {
		t.Fatalf("ferramenta não registrada: %v", reg.Defs())
	}
	if !f.Sensivel() {
		t.Error("servidor não confiável deve exigir aprovação")
	}
	if !json.Valid(f.Def().Parametros) || !strings.Contains(f.Def().Descricao, "MCP t") {
		t.Errorf("def: %+v", f.Def())
	}
	out, err := f.Executa(context.Background(), json.RawMessage(`{"texto":"oi"}`))
	if err != nil || out != "eco: oi" {
		t.Fatalf("executa: %q %v", out, err)
	}
}

func TestAmbienteMinimo(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-nao-pode-vazar")
	env := strings.Join(ambienteMinimo(map[string]string{"MEU": "1"}), "\n")
	if strings.Contains(env, "sk-nao-pode-vazar") || !strings.Contains(env, "MEU=1") {
		t.Fatalf("ambiente: %s", env)
	}
}

func TestNomeFerramenta(t *testing.T) {
	if n := NomeFerramenta("srv", "ler arquivo/x"); n != "mcp_srv_ler_arquivo_x" {
		t.Fatal(n)
	}
	if len(NomeFerramenta("s", strings.Repeat("a", 100))) > 64 {
		t.Fatal("nome longo demais")
	}
}

func TestNomeServidorSemSublinhado(t *testing.T) {
	s := Servidor{Nome: "a_b", Tipo: "http", URL: "https://exemplo.org/mcp"}
	if err := s.Valida(); err == nil {
		t.Fatal(`"_" no nome do servidor deveria ser recusado (colisão de nomes de ferramenta)`)
	}
}
