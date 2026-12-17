// Comando principal do core da Cutiazinha (modo web/servidor local).
//
// Variáveis de ambiente:
//
//	CUTIAZINHA_DADOS   pasta de dados (padrão: <config do sistema>/Cutiazinha)
//	CUTIAZINHA_DB      caminho do banco (padrão: <dados>/cutiazinha.db)
//	CUTIAZINHA_HOST    endereço de escuta (padrão: 127.0.0.1)
//	CUTIAZINHA_PORT    porta (padrão: 8080)
//	CUTIAZINHA_TOKEN   token fixo (padrão: gerado a cada início)
//	CUTIAZINHA_SENHA   deriva a chave mestra de uma senha (Argon2id)
//	CUTIAZINHA_UI_DIR  pasta com a interface compilada (ui-shared/dist)
//	CUTIAZINHA_MOCK=1  provedores de demonstração, sem rede
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"cutiazinha/core/brain"
	"cutiazinha/core/router"
	"cutiazinha/core/seguranca"
)

// PastaDados devolve a pasta de dados da Cutiazinha.
func PastaDados() string {
	if d := os.Getenv("CUTIAZINHA_DADOS"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "Cutiazinha")
}

func main() {
	dados := PastaDados()
	chave, err := seguranca.CarregaOuCriaChave(dados)
	if err != nil {
		log.Fatalf("falha ao preparar a chave de criptografia: %v", err)
	}
	cifra, err := seguranca.NovaCifra(chave)
	if err != nil {
		log.Fatalf("falha na criptografia: %v", err)
	}

	caminhoDB := os.Getenv("CUTIAZINHA_DB")
	if caminhoDB == "" {
		caminhoDB = filepath.Join(dados, "cutiazinha.db")
	}
	storage, err := brain.NovoArmazenamentoLocal(caminhoDB, brain.ComCifra(cifra))
	if err != nil {
		log.Fatalf("falha ao inicializar storage: %v", err)
	}

	op := router.Opcoes{
		Token:    os.Getenv("CUTIAZINHA_TOKEN"),
		DirDados: dados,
		DirUI:    os.Getenv("CUTIAZINHA_UI_DIR"),
	}
	if extra := os.Getenv("CUTIAZINHA_ORIGENS"); extra != "" {
		op.Origens = append(append([]string{}, router.OrigensPadrao...), strings.Split(extra, ",")...)
	}
	if hosts := os.Getenv("CUTIAZINHA_HOSTS"); hosts != "" {
		op.Hosts = strings.Split(hosts, ",")
	}
	srv := router.NovoServidor(storage, op)
	defer srv.Fecha()

	endereco := router.EnderecoPadrao("8080")
	fmt.Printf("🦝 Cutiazinha core rodando em http://%s\n", endereco)
	fmt.Printf("🔑 Token de sessão: %s\n", srv.Token())
	if op.DirUI != "" {
		fmt.Printf("🌐 Abra: http://%s/#token=%s\n", endereco, srv.Token())
	} else {
		fmt.Printf("🌐 UI em desenvolvimento: http://localhost:5173/#token=%s\n", srv.Token())
	}
	if err := srv.Inicia(endereco); err != nil {
		log.Fatalf("falha ao iniciar servidor: %v", err)
	}
}
