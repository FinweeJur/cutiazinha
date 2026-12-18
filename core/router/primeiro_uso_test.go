package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ollamaFalso imita as rotas do Ollama usadas no primeiro uso.
func ollamaFalso(t *testing.T, modelos ...string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	pulls := &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			fmt.Fprint(w, `{"version":"0.9.0"}`)
		case "/api/tags":
			var ms []map[string]any
			for _, m := range modelos {
				ms = append(ms, map[string]any{"name": m, "size": 2000})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"models": ms})
		case "/api/pull":
			pulls.Add(1)
			var b struct{ Model string }
			_ = json.NewDecoder(r.Body).Decode(&b)
			if b.Model == "nao-existe:1b" {
				fmt.Fprintln(w, `{"error":"pull model manifest: file does not exist"}`)
				return
			}
			fmt.Fprintln(w, `{"status":"pulling manifest"}`)
			fmt.Fprintln(w, `{"status":"pulling abc","total":100,"completed":50}`)
			fmt.Fprintln(w, `{"status":"success"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, pulls
}

func pegaEstado(t *testing.T, a *ambiente) estadoLocal {
	t.Helper()
	rec := a.req(t, http.MethodGet, "/api/local/estado", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("estado: %d %s", rec.Code, rec.Body)
	}
	var e estadoLocal
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestEstadoLocalSemOllama(t *testing.T) {
	a := novoAmbiente(t)
	// Porta fechada: um servidor que já foi encerrado.
	morto := httptest.NewServer(http.NotFoundHandler())
	morto.Close()
	_ = a.storage.DefineConfig("ollama_base_url", morto.URL)

	e := pegaEstado(t, a)
	if e.Ollama.Rodando || e.Pronto || e.Concluido {
		t.Fatalf("sem Ollama não pode estar rodando/pronto/concluído: %+v", e)
	}
	if e.Modo != "local" {
		t.Fatalf("modo padrão deveria ser local, veio %q", e.Modo)
	}
	if e.Ollama.Modelos == nil {
		t.Fatal("modelos deve ser lista vazia, não null (a UI itera nela)")
	}
}

func TestEstadoLocalComModelo(t *testing.T) {
	a := novoAmbiente(t)
	ol, _ := ollamaFalso(t, "llama3.2:3b", "qwen2.5")
	_ = a.storage.DefineConfig("ollama_base_url", ol.URL)

	e := pegaEstado(t, a)
	if !e.Ollama.Rodando || e.Ollama.Versao != "0.9.0" || len(e.Ollama.Modelos) != 2 {
		t.Fatalf("Ollama deveria aparecer com 2 modelos: %+v", e.Ollama)
	}
	if !e.Ollama.ModeloPronto || !e.Pronto {
		t.Fatalf("modelo padrão instalado deveria deixar tudo pronto: %+v", e)
	}
	if !e.Ollama.Local {
		t.Fatal("127.0.0.1 é local")
	}

	// "qwen2.5" equivale a "qwen2.5:latest".
	_ = a.storage.DefineConfig("modelo_local", "qwen2.5:latest")
	if e := pegaEstado(t, a); !e.Ollama.ModeloPronto {
		t.Fatal("qwen2.5 e qwen2.5:latest são o mesmo modelo")
	}
}

func TestPrimeiroUsoConcluido(t *testing.T) {
	a := novoAmbiente(t)
	if rec := a.req(t, http.MethodPost, "/api/config", map[string]string{"primeiro_uso_concluido": "1"}); rec.Code != http.StatusOK {
		t.Fatalf("salvar: %d %s", rec.Code, rec.Body)
	}
	if e := pegaEstado(t, a); !e.Concluido {
		t.Fatal("deveria estar concluído")
	}
	if rec := a.req(t, http.MethodPost, "/api/config", map[string]string{"primeiro_uso_concluido": "talvez"}); rec.Code == http.StatusOK {
		t.Fatal("valor inválido aceito")
	}
}

func TestBaixarModelo(t *testing.T) {
	a := novoAmbiente(t)
	ol, pulls := ollamaFalso(t)
	_ = a.storage.DefineConfig("ollama_base_url", ol.URL)

	rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "gemma3:4b"})
	corpo := rec.Body.String()
	if !strings.Contains(corpo, "event: progresso") || !strings.Contains(corpo, `"completo":50`) || !strings.Contains(corpo, "event: fim") {
		t.Fatalf("stream inesperado:\n%s", corpo)
	}
	if v, _ := a.storage.PegaConfig("modelo_local"); v != "gemma3:4b" {
		t.Fatalf("modelo baixado deveria virar o modelo local, veio %q", v)
	}

	rec = a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "nao-existe:1b"})
	if !strings.Contains(rec.Body.String(), "event: erro") {
		t.Fatalf("erro do Ollama deveria virar evento erro:\n%s", rec.Body)
	}

	antes := pulls.Load()
	for _, ruim := range []string{"", "../../etc", "a b", "-rf", strings.Repeat("x", 200), "modelo;rm", "a\nb"} {
		if rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": ruim}); rec.Code != http.StatusBadRequest {
			t.Errorf("nome %q deveria ser recusado, veio %d", ruim, rec.Code)
		}
	}
	if pulls.Load() != antes {
		t.Fatal("nome inválido chegou ao Ollama")
	}
}

func TestBaixarModeloSemToken(t *testing.T) {
	a := novoAmbiente(t)
	rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "llama3.2:3b"},
		func(r *http.Request) { r.Header.Del("Authorization") })
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token deveria ser 401, veio %d", rec.Code)
	}
}

// ollamaCom cria um Ollama falso com um /api/pull sob medida.
func ollamaCom(t *testing.T, pull http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/pull" {
			pull(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestBaixarModeloCasosDeBorda(t *testing.T) {
	casos := []struct {
		nome       string
		pull       http.HandlerFunc
		querStatus int
		querTexto  string
	}{
		{"ollama recusa (500)", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }, http.StatusBadGateway, "código 500"},
		{"termina sem success", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, `{"status":"pulling","total":10,"completed":5}`)
		}, http.StatusOK, "parou antes de terminar"},
		{"linha malformada é ignorada", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, `lixo{{{`)
			fmt.Fprintln(w, `{"status":"success"}`)
		}, http.StatusOK, "event: fim"},
		{"números mentirosos são saneados", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, `{"status":"x","total":-5,"completed":-9}`)
			fmt.Fprintln(w, `{"status":"x","total":10,"completed":999}`)
			fmt.Fprintln(w, `{"status":"success"}`)
		}, http.StatusOK, `"completo":10,"status":"x","total":10`},
		{"linha gigante não trava", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, `{"status":"`+strings.Repeat("a", 2<<20)+`"}`)
		}, http.StatusOK, "parou antes de terminar"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente(t)
			_ = a.storage.DefineConfig("ollama_base_url", ollamaCom(t, c.pull))
			rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "llama3.2:3b"})
			if rec.Code != c.querStatus || !strings.Contains(rec.Body.String(), c.querTexto) {
				t.Fatalf("status %d, corpo:\n%.400s", rec.Code, rec.Body)
			}
			if strings.Contains(c.querTexto, "event: fim") {
				return
			}
			if v, _ := a.storage.PegaConfig("modelo_local"); v != "" && !strings.Contains(c.querTexto, "completo") {
				t.Fatalf("modelo_local mudou sem download completo: %q", v)
			}
		})
	}
}

func TestBaixarModeloOrdemDosEventos(t *testing.T) {
	a := novoAmbiente(t)
	ol, _ := ollamaFalso(t)
	_ = a.storage.DefineConfig("ollama_base_url", ol.URL)
	corpo := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "llama3.2:3b"}).Body.String()
	p, f := strings.Index(corpo, "event: progresso"), strings.Index(corpo, "event: fim")
	if p < 0 || f < 0 || p > f {
		t.Fatalf("esperava progresso antes de fim:\n%s", corpo)
	}
}

func TestBaixarModeloCanceladoNaoMudaNada(t *testing.T) {
	a := novoAmbiente(t)
	trava := make(chan struct{})
	t.Cleanup(func() { close(trava) })
	_ = a.storage.DefineConfig("ollama_base_url", ollamaCom(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"status":"pulling","total":10,"completed":1}`)
		w.(http.Flusher).Flush()
		select {
		case <-trava:
		case <-r.Context().Done():
		}
	}))
	srv := httptest.NewServer(a.h)
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/api/local/baixar", strings.NewReader(`{"modelo":"llama3.2:3b"}`))
	req.Header.Set("Authorization", "Bearer "+tokenTeste)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 256)
	n, _ := resp.Body.Read(buf) // chegou o 1º progresso
	if !strings.Contains(string(buf[:n]), "progresso") {
		t.Fatalf("esperava progresso: %q", buf[:n])
	}

	// Enquanto um download roda, outro é recusado.
	if rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "gemma3:4b"}); rec.Code != http.StatusConflict {
		t.Fatalf("2º download simultâneo deveria dar 409, veio %d", rec.Code)
	}

	cancel()
	resp.Body.Close()
	// O servidor libera a vaga depois do cancelamento.
	deadline := time.Now().Add(3 * time.Second)
	for a.srv.baixando.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if a.srv.baixando.Load() {
		t.Fatal("a vaga de download não foi liberada após cancelar")
	}
	if v, _ := a.storage.PegaConfig("modelo_local"); v != "" {
		t.Fatalf("cancelar não pode mudar o modelo local: %q", v)
	}
}

func TestBaixarModeloInatividade(t *testing.T) {
	antes := inatividadeDownload
	inatividadeDownload = 150 * time.Millisecond
	t.Cleanup(func() { inatividadeDownload = antes })

	a := novoAmbiente(t)
	_ = a.storage.DefineConfig("ollama_base_url", ollamaCom(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"status":"pulling"}`)
		w.(http.Flusher).Flush()
		<-r.Context().Done() // fica mudo até o core desistir
	}))
	rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "llama3.2:3b"})
	if !strings.Contains(rec.Body.String(), "muito tempo sem responder") {
		t.Fatalf("esperava erro de inatividade:\n%s", rec.Body)
	}
}

func TestModelosNuvemDoOllama(t *testing.T) {
	a := novoAmbiente(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			fmt.Fprint(w, `{"version":"0.12.0"}`)
		case "/api/tags":
			fmt.Fprint(w, `{"models":[{"name":"llama3.2:3b"},{"name":"gpt-oss:120b-cloud"},{"name":"outro:1b","remote_host":"https://ollama.com:443"}]}`)
		}
	}))
	defer srv.Close()
	_ = a.storage.DefineConfig("ollama_base_url", srv.URL)
	e := pegaEstado(t, a)
	if len(e.Ollama.Modelos) != 1 || e.Ollama.Modelos[0].Nome != "llama3.2:3b" {
		t.Fatalf("modelos de nuvem deveriam ficar de fora: %+v", e.Ollama.Modelos)
	}
	if rec := a.req(t, http.MethodPost, "/api/local/baixar", map[string]string{"modelo": "gpt-oss:120b-cloud"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("baixar modelo -cloud deveria ser recusado, veio %d", rec.Code)
	}
}

func TestEstadoLocalTagsFalhamEllamaCpp(t *testing.T) {
	a := novoAmbiente(t)
	saude := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			fmt.Fprint(w, `{"version":"1"}`)
		case "/health":
			w.WriteHeader(saude)
		default:
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	_ = a.storage.DefineConfig("ollama_base_url", srv.URL)
	_ = a.storage.DefineConfig("llamacpp_base_url", srv.URL)
	e := pegaEstado(t, a)
	if !e.Ollama.Rodando || e.Ollama.Modelos == nil || len(e.Ollama.Modelos) != 0 {
		t.Fatalf("tags falhando: rodando com lista vazia (não null): %+v", e.Ollama)
	}
	if e.LlamaCpp == nil || !e.LlamaCpp.Rodando || !e.Pronto {
		t.Fatalf("llama.cpp saudável deveria deixar pronto: %+v", e)
	}
	saude = http.StatusServiceUnavailable
	if e := pegaEstado(t, a); e.LlamaCpp.Rodando || e.Pronto {
		t.Fatalf("llama.cpp com 503 não está pronto: %+v", e)
	}
}

func TestEnderecoComQueryRecusado(t *testing.T) {
	a := novoAmbiente(t)
	for _, u := range []string{"http://h:1/x?a=", "http://h:1/#frag", "http://h:1/?"} {
		if rec := a.req(t, http.MethodPost, "/api/config", map[string]string{"ollama_base_url": u}); rec.Code == http.StatusOK {
			t.Errorf("%q deveria ser recusado", u)
		}
	}
	e := pegaEstado(t, a)
	if !e.Ollama.Local {
		t.Fatal("padrão localhost é local")
	}
}
