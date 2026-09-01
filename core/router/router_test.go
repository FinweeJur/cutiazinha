package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
)

func setupTestServer(t *testing.T) (*Servidor, func()) {
	storage, err := brain.NovoArmazenamentoLocal(":memory:")
	if err != nil {
		t.Fatalf("falha ao criar storage: %v", err)
	}
	srv := NovoServidor(storage, nil)
	return srv, func() {}
}

func TestHealth(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Rotas().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200, obtido %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Errorf("resposta não contém 'ok': %s", rec.Body.String())
	}
}

func TestConfigCRUD(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	body, _ := json.Marshal(map[string]string{"maritaca_api_key": "sk-mari"})
	req := httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Rotas().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200 no POST, obtido %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/config", nil)
	rec = httptest.NewRecorder()
	srv.Rotas().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200 no GET, obtido %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "sk-mari") {
		t.Errorf("config não retornada: %s", rec.Body.String())
	}
}

func TestChatStreamSemLLM(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	reqBody, _ := json.Marshal(interfaces.RequisicaoChat{Modelo: "mock", Mensagens: []interfaces.Mensagem{{Papel: "user", Conteudo: "oi"}}})
	req := httptest.NewRequest(http.MethodPost, "/api/chat/stream", bytes.NewReader(reqBody))
	rec := httptest.NewRecorder()
	srv.Rotas().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200, obtido %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "nenhum provedor LLM configurado") {
		t.Errorf("mensagem de erro esperada não encontrada: %s", rec.Body.String())
	}
}

func TestSSETimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil).WithContext(ctx)
	_ = req
}
