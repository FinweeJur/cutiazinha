package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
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
