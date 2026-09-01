package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"cutiazinha/adapters/llm/deepseek"
	"cutiazinha/adapters/llm/maritaca"
	"cutiazinha/adapters/llm/ollama"
	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/router"
)

// App é a aplicação Wails que envelopa o core Cutiazinha.
type App struct {
	ctx     context.Context
	storage interfaces.IStorage
}

// NewApp cria uma nova aplicação.
func NewApp() *App {
	return &App{}
}

// startup é chamado quando o app inicia. Inicia o core em uma goroutine.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	go func() {
		if err := a.iniciarCore(); err != nil {
			log.Printf("falha no core: %v", err)
		}
	}()
}

// iniciarCore inicializa storage, roteador e servidor HTTP.
func (a *App) iniciarCore() error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	appDir := filepath.Join(dir, "Cutiazinha")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return err
	}
	caminhoDB := filepath.Join(appDir, "cutiazinha.db")

	storage, err := brain.NovoArmazenamentoLocal(caminhoDB)
	if err != nil {
		return fmt.Errorf("falha ao inicializar storage: %w", err)
	}
	a.storage = storage

	roteador := montarRoteador(storage)
	srv := router.NovoServidor(storage, roteador)

	porta := os.Getenv("CUTIAZINHA_PORT")
	if porta == "" {
		porta = "18080"
	}

	log.Printf("Cutiazinha core rodando em http://localhost:%s", porta)
	return srv.Inicia(":" + porta)
}

func montarRoteador(storage interfaces.IStorage) *brain.RoteadorTarefas {
	configs, _ := storage.ListaConfigs()

	baseOllama := configs["ollama_base_url"]
	if baseOllama == "" {
		baseOllama = "http://localhost:11434"
	}
	provedorLocal := ollama.Novo(baseOllama, configs["modelo_local"])

	var provedorRemoto interfaces.ILLM
	switch configs["provedor_remoto"] {
	case "maritaca":
		provedorRemoto = maritaca.Novo(configs["maritaca_api_key"], configs["modelo_remoto"])
	default:
		provedorRemoto = deepseek.Novo(configs["deepseek_api_key"], configs["modelo_remoto"])
	}

	modo := brain.ModoRoteamento(configs["roteamento_modo"])
	if modo == "" {
		modo = brain.ModoAuto
	}

	return brain.NovoRoteadorTarefas(provedorLocal, provedorRemoto, modo)
}

// CoreURL retorna a URL do servidor core para a UI se conectar.
func (a *App) CoreURL() string {
	porta := os.Getenv("CUTIAZINHA_PORT")
	if porta == "" {
		porta = "18080"
	}
	return fmt.Sprintf("http://localhost:%s", porta)
}
