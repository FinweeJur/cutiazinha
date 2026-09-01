package main

import (
	"fmt"
	"log"
	"os"

	"cutiazinha/adapters/llm/deepseek"
	"cutiazinha/adapters/llm/maritaca"
	"cutiazinha/adapters/llm/ollama"
	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/router"
)

func main() {
	caminhoDB := os.Getenv("CUTIAZINHA_DB")
	if caminhoDB == "" {
		caminhoDB = "cutiazinha.db"
	}

	storage, err := brain.NovoArmazenamentoLocal(caminhoDB)
	if err != nil {
		log.Fatalf("falha ao inicializar storage: %v", err)
	}

	roteador := montarRoteador(storage)
	srv := router.NovoServidor(storage, roteador)

	porta := os.Getenv("CUTIAZINHA_PORT")
	if porta == "" {
		porta = "8080"
	}

	fmt.Printf("Cutiazinha core rodando em http://localhost:%s\n", porta)
	if err := srv.Inicia(":" + porta); err != nil {
		log.Fatalf("falha ao iniciar servidor: %v", err)
	}
}

// montarRoteador lê as configs e instancia os adapters ativos.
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
