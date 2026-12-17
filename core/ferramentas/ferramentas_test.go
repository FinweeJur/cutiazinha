package ferramentas

import (
	"context"
	"cutiazinha/core/interfaces"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInterpretaDDG(t *testing.T) {
	pagina := `<a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fwww.gov.br%2Fpt&amp;rut=x">Portal <b>gov.br</b></a>
	<a class="result__snippet" href="x">Serviços &amp; informações</a>`
	r := InterpretaDDG(pagina)
	if len(r) != 1 || r[0].URL != "https://www.gov.br/pt" || r[0].Titulo != "Portal gov.br" || r[0].Trecho != "Serviços & informações" {
		t.Fatalf("resultado: %+v", r)
	}
}

func TestHTMLParaTexto(t *testing.T) {
	h := `<html><head><title>x</title><script>alert(1)</script></head><body><h1>Olá</h1><p>Texto &eacute; bom</p><style>p{}</style></body></html>`
	got := HTMLParaTexto(h)
	if strings.Contains(got, "alert") || strings.Contains(got, "p{}") || !strings.Contains(got, "Olá") || !strings.Contains(got, "Texto é bom") {
		t.Fatalf("texto: %q", got)
	}
}

func TestLerPaginaBloqueiaInterno(t *testing.T) {
	for _, u := range []string{"http://127.0.0.1:8080/api/config", "file:///etc/passwd", "http://169.254.169.254/"} {
		_, err := LerPagina{}.Executa(context.Background(), json.RawMessage(`{"url":"`+u+`"}`))
		if err == nil {
			t.Errorf("%s deveria ser bloqueada", u)
		}
	}
}

func TestLerPaginaLimitaERecusaBinario(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bin" {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write([]byte{0, 1, 2})
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<p>" + strings.Repeat("palavra ", 5000) + "</p>"))
	}))
	defer srv.Close()
	l := LerPagina{Cliente: srv.Client(), PermitirInterno: true}
	txt, err := l.Executa(context.Background(), json.RawMessage(`{"url":"`+srv.URL+`"}`))
	if err != nil || len([]rune(txt)) > 8001 {
		t.Fatalf("limite: %v %d", err, len(txt))
	}
	if _, err := l.Executa(context.Background(), json.RawMessage(`{"url":"`+srv.URL+`/bin"}`)); err == nil {
		t.Fatal("binário deveria ser recusado")
	}
}

func TestBuscaSearxng(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("format") != "json" || r.URL.Query().Get("q") != "software livre" {
			http.Error(w, "x", 400)
			return
		}
		w.Write([]byte(`{"results":[{"title":"FSF","url":"https://fsf.org","content":"liberdade"}]}`))
	}))
	defer srv.Close()
	out, err := Busca{Provedor: "searxng", SearxngURL: srv.URL}.Executa(context.Background(), json.RawMessage(`{"consulta":"software livre"}`))
	if err != nil || !strings.Contains(out, "fsf.org") {
		t.Fatalf("busca: %v %s", err, out)
	}
	if _, err := (Busca{}).Executa(context.Background(), json.RawMessage(`{}`)); err == nil {
		t.Fatal("consulta vazia deveria falhar")
	}
}

func TestRegistroOrdenado(t *testing.T) {
	r := NovoRegistro()
	if !r.Vazio() {
		t.Fatal("deveria começar vazio")
	}
	r.Adiciona(LerPagina{})
	r.Adiciona(Busca{})
	d := r.Defs()
	if d[0].Nome != "busca_web" || d[1].Nome != "ler_pagina" {
		t.Fatalf("ordem: %v", d)
	}
	for _, def := range d {
		if !json.Valid(def.Parametros) {
			t.Errorf("schema inválido em %s", def.Nome)
		}
	}
}

func TestRegistroNaoSobrescreve(t *testing.T) {
	r := NovoRegistro()
	if !r.Adiciona(Simples{D: interfaces.DefFerramenta{Nome: "x"}}) {
		t.Fatal("primeira deveria entrar")
	}
	if r.Adiciona(Simples{D: interfaces.DefFerramenta{Nome: "x"}, Sens: true}) {
		t.Fatal("segunda com o mesmo nome não pode substituir a primeira")
	}
	if f, _ := r.Pega("x"); f.Sensivel() {
		t.Fatal("a ferramenta original foi trocada")
	}
}
