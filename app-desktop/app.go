package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"

	"cutiazinha/core/brain"
	"cutiazinha/core/router"
	"cutiazinha/core/seguranca"
)

// App é a aplicação Wails que envelopa o core Cutiazinha.
type App struct {
	ctx      context.Context
	servidor *router.Servidor
	url      string
	erro     error
}

// NewApp cria uma nova aplicação.
func NewApp() *App {
	return &App{}
}

// startup é chamado quando o app inicia. O core sobe numa porta livre
// de 127.0.0.1 (só a própria máquina acessa) e exige token.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := a.iniciarCore(); err != nil {
		a.erro = err
		log.Printf("falha no core: %v", err)
	}
}

func (a *App) shutdown(_ context.Context) {
	if a.servidor != nil {
		a.servidor.Fecha()
	}
}

func (a *App) iniciarCore() error {
	dados := os.Getenv("CUTIAZINHA_DADOS")
	if dados == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dados = filepath.Join(base, "Cutiazinha")
	}
	chave, err := seguranca.CarregaOuCriaChave(dados)
	if err != nil {
		return fmt.Errorf("falha ao preparar a chave de criptografia: %w", err)
	}
	cifra, err := seguranca.NovaCifra(chave)
	if err != nil {
		return err
	}
	storage, err := brain.NovoArmazenamentoLocal(filepath.Join(dados, "cutiazinha.db"), brain.ComCifra(cifra))
	if err != nil {
		return fmt.Errorf("falha ao inicializar storage: %w", err)
	}

	porta := os.Getenv("CUTIAZINHA_PORT")
	if porta == "" {
		porta = "0" // porta livre escolhida pelo sistema
	}
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", porta))
	if err != nil {
		return err
	}
	a.servidor = router.NovoServidor(storage, router.Opcoes{DirDados: dados})
	a.url = "http://" + l.Addr().String()
	go func() {
		if err := a.servidor.Serve(l); err != nil {
			log.Printf("core parou: %v", err)
		}
	}()
	log.Printf("Cutiazinha core rodando em %s", a.url)
	return nil
}

// CoreURL retorna a URL do servidor core para a UI se conectar.
func (a *App) CoreURL() (string, error) {
	if a.erro != nil {
		return "", a.erro
	}
	return a.url, nil
}

// CoreToken entrega o token de sessão à UI embarcada (nunca vai para a rede).
func (a *App) CoreToken() string {
	if a.servidor == nil {
		return ""
	}
	return a.servidor.Token()
}
