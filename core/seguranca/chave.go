package seguranca

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	arquivoChave = "chave.mestra"
	arquivoSal   = "chave.sal"
)

// CarregaOuCriaChave devolve a chave mestra de 32 bytes.
//
// Duas formas, ambas em Go puro (funcionam no Desktop e no Android):
//  1. Se a variável CUTIAZINHA_SENHA existir, a chave é derivada dela com
//     Argon2id (o sal fica em <dir>/chave.sal — o sal não é segredo).
//  2. Senão, uma chave aleatória é gerada e salva em <dir>/chave.mestra
//     com permissão 0600 (só a sua conta lê).
//
// Perdeu a chave? O histórico e as chaves de API cifradas não voltam.
// Faça backup do arquivo (ou use a senha).
func CarregaOuCriaChave(dir string) ([]byte, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("falha ao criar pasta de dados: %w", err)
	}
	if senha := os.Getenv("CUTIAZINHA_SENHA"); senha != "" {
		return chaveDeSenha(dir, senha)
	}
	caminho := filepath.Join(dir, arquivoChave)
	dados, err := os.ReadFile(caminho) // #nosec G304 -- pasta de dados da própria aplicação
	if err == nil {
		chave, err := hex.DecodeString(string(trimEspaco(dados)))
		if err != nil || len(chave) != TamanhoChave {
			return nil, errors.New("arquivo chave.mestra corrompido")
		}
		avisaPermissao(caminho)
		return chave, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	chave := make([]byte, TamanhoChave)
	if _, err := rand.Read(chave); err != nil {
		return nil, err
	}
	// O_EXCL evita sobrescrever uma chave criada ao mesmo tempo por outro processo.
	f, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("falha ao salvar chave mestra: %w", err)
	}
	defer f.Close()
	if _, err := f.WriteString(hex.EncodeToString(chave)); err != nil {
		return nil, err
	}
	return chave, nil
}

func chaveDeSenha(dir, senha string) ([]byte, error) {
	caminho := filepath.Join(dir, arquivoSal)
	sal, err := os.ReadFile(caminho) // #nosec G304 -- pasta de dados da própria aplicação
	if errors.Is(err, os.ErrNotExist) {
		sal, err = NovoSal()
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(caminho, sal, 0o600); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if len(sal) != TamanhoSal {
		return nil, errors.New("arquivo chave.sal corrompido")
	}
	return DerivaChave(senha, sal), nil
}

func avisaPermissao(caminho string) {
	info, err := os.Stat(caminho)
	if err != nil {
		return
	}
	if info.Mode().Perm()&0o077 != 0 {
		// Corrige silenciosamente: só a conta dona deve ler a chave.
		_ = os.Chmod(caminho, 0o600)
	}
}

func trimEspaco(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r' || b[len(b)-1] == ' ') {
		b = b[:len(b)-1]
	}
	return b
}

// GeraToken cria um token aleatório de 256 bits em hexadecimal.
func GeraToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// TokensIguais compara em tempo constante (evita ataque de tempo).
func TokensIguais(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// GeraID cria um identificador aleatório curto (128 bits).
func GeraID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
