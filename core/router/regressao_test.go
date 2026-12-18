package router

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"cutiazinha/adapters/llm"
	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

type llmMarcado struct {
	*llm.MockLLM
	local bool
}

func (l llmMarcado) Local() bool { return l.local }

// ambienteLocal: modo "Sempre no computador" com um provedor local e um na nuvem.
func ambienteLocal(t *testing.T) *ambiente {
	t.Helper()
	casa, nuvem := llm.NovoMockLLM("Casa"), llm.NovoMockLLM("Nuvem")
	casa.Atraso, nuvem.Atraso = 0, 0
	l, n := llmMarcado{casa, true}, llmMarcado{nuvem, false}
	cifra, _ := seguranca.NovaCifra(bytes.Repeat([]byte{7}, 32))
	storage, err := brain.NovoArmazenamentoLocal(":memory:", brain.ComCifra(cifra))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.Fecha() })
	montador := func(interfaces.IStorage) *brain.RoteadorTarefas {
		r := brain.NovoRoteadorTarefas(l, n, brain.ModoLocal)
		r.Todos = []interfaces.ILLM{l, n}
		r.Reserva = r.Todos
		return r
	}
	srv := NovoServidor(storage, Opcoes{Token: tokenTeste, Montador: montador, LimiteTaxa: 1000})
	return &ambiente{srv: srv, h: srv.Rotas(), storage: storage}
}

func TestModoLocalPresetNaoVaiParaNuvem(t *testing.T) {
	a := ambienteLocal(t)
	rec := a.req(t, http.MethodPost, "/api/presets", map[string]any{"nome": "Nuvem sempre", "provedor": "Nuvem"})
	if rec.Code != http.StatusOK {
		t.Fatalf("preset: %d %s", rec.Code, rec.Body)
	}
	id := strings.Split(strings.Split(rec.Body.String(), `"id":"`)[1], `"`)[0]
	rec = a.req(t, http.MethodPost, "/api/chat/stream", map[string]any{
		"preset_id": id,
		"mensagens": []map[string]string{{"role": "user", "content": "oi"}},
	})
	for _, e := range lerEventos(t, rec.Body.String()) {
		if e.Tipo == "provedor" && e.Dados["nome"] == "Nuvem" {
			t.Fatal("modo local mandou a conversa para a nuvem via preset")
		}
	}
}

func TestModoLocalCompararSoComLocais(t *testing.T) {
	a := ambienteLocal(t)
	rec := a.req(t, http.MethodPost, "/api/comparar", map[string]any{"prompt": "oi", "provedores": []string{"Casa", "Nuvem"}})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("comparar no modo local com só 1 provedor local deveria dar 400: %d %s", rec.Code, rec.Body)
	}
}

func TestCompararSemDuplicados(t *testing.T) {
	m1, m2 := llm.NovoMockLLM("Um"), llm.NovoMockLLM("Dois")
	a := novoAmbiente(t, m1, m2)
	rec := a.req(t, http.MethodPost, "/api/comparar", map[string]any{"prompt": "oi", "provedores": []string{"Um", "um"}})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("o mesmo provedor duas vezes deveria dar 400: %d", rec.Code)
	}
}

func TestMensagem413ComTamanhoCerto(t *testing.T) {
	a := novoAmbiente(t)
	rec := a.req(t, http.MethodPost, "/api/aprovacao/x", `{"aprovado":"`+strings.Repeat("a", 8<<10)+`"}`)
	if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "4 KB") {
		t.Fatalf("413 com tamanho errado: %d %s", rec.Code, rec.Body)
	}
}

func TestTokenExigePrefixoBearer(t *testing.T) {
	a := novoAmbiente(t)
	rec := a.req(t, http.MethodGet, "/api/config", nil, func(r *http.Request) {
		r.Header.Set("Authorization", tokenTeste)
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token sem 'Bearer ' deveria dar 401: %d", rec.Code)
	}
}

func TestTrocarURLApagaChaveMascarada(t *testing.T) {
	a := novoAmbiente(t)
	a.req(t, http.MethodPost, "/api/config", map[string]string{"generico_base_url": "https://bom.exemplo", "generico_api_key": "sk-segredo-123456"})
	cfg := a.req(t, http.MethodGet, "/api/config", nil).Body.String()
	mascara := strings.Split(strings.Split(cfg, `"generico_api_key":"`)[1], `"`)[0]
	// Ataque: troca só a URL, devolvendo a chave mascarada.
	a.req(t, http.MethodPost, "/api/config", map[string]string{"generico_base_url": "https://atacante.exemplo", "generico_api_key": mascara})
	if v, _ := a.storage.PegaConfig("generico_api_key"); v != "" {
		t.Fatal("a chave antiga seguiu para o novo servidor")
	}
	// Mesma URL + máscara: a chave fica.
	a.req(t, http.MethodPost, "/api/config", map[string]string{"generico_base_url": "https://bom.exemplo", "generico_api_key": "sk-outra-987654"})
	a.req(t, http.MethodPost, "/api/config", map[string]string{"generico_base_url": "https://bom.exemplo", "generico_api_key": "••••7654"})
	if v, _ := a.storage.PegaConfig("generico_api_key"); v != "sk-outra-987654" {
		t.Fatalf("chave sumiu sem troca de URL: %q", v)
	}
}

func TestBuscaWebDesligadaNoModoLocal(t *testing.T) {
	a := novoAmbiente(t)
	reg := a.srv.montaFerramentas(map[string]string{"busca_web_ativa": "1", "roteamento_modo": "local"})
	if _, ok := reg.Pega("busca_web"); ok {
		t.Fatal("busca web não deveria existir no modo local")
	}
	reg = a.srv.montaFerramentas(map[string]string{"busca_web_ativa": "1", "roteamento_modo": "auto"})
	f, ok := reg.Pega("ler_pagina")
	if !ok || !f.Sensivel() {
		t.Fatal("ler_pagina deve existir e pedir aprovação (anti-exfiltração)")
	}
}
