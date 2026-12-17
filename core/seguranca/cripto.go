// Package seguranca reúne criptografia em repouso, tokens de sessão,
// mascaramento de segredos e proteção contra SSRF.
//
// Analogia: é o "cadeado" da casa. A chave mestra fica num arquivo só seu;
// tudo que é sensível no banco (chaves de API, histórico) vira texto cifrado.
package seguranca

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// PrefixoCifrado marca valores cifrados no banco (versão 1: AES-256-GCM).
const PrefixoCifrado = "v1:"

// TamanhoChave é o tamanho da chave AES-256 em bytes.
const TamanhoChave = 32

// ErrDecifrar é retornado quando o texto foi adulterado ou a chave está errada.
var ErrDecifrar = errors.New("não foi possível decifrar: chave errada ou dado adulterado")

// Cifra cifra e decifra textos com AES-256-GCM.
type Cifra struct {
	aead cipher.AEAD
}

// NovaCifra cria uma Cifra a partir de uma chave de 32 bytes.
func NovaCifra(chave []byte) (*Cifra, error) {
	if len(chave) != TamanhoChave {
		return nil, fmt.Errorf("chave deve ter %d bytes, recebeu %d", TamanhoChave, len(chave))
	}
	bloco, err := aes.NewCipher(chave)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(bloco)
	if err != nil {
		return nil, err
	}
	return &Cifra{aead: aead}, nil
}

// CifrarBytes cifra dados arbitrários; o resultado é nonce||ciphertext.
// dadosAssociados (opcional) amarra o texto a um contexto (ex.: nome da chave).
func (c *Cifra) CifrarBytes(dados, dadosAssociados []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("falha ao gerar nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, dados, dadosAssociados), nil
}

// DecifrarBytes desfaz CifrarBytes.
func (c *Cifra) DecifrarBytes(cifrado, dadosAssociados []byte) ([]byte, error) {
	n := c.aead.NonceSize()
	if len(cifrado) < n+c.aead.Overhead() {
		return nil, ErrDecifrar
	}
	claro, err := c.aead.Open(nil, cifrado[:n], cifrado[n:], dadosAssociados)
	if err != nil {
		return nil, ErrDecifrar
	}
	return claro, nil
}

// Cifrar cifra um texto e devolve "v1:<base64>".
// Texto vazio continua vazio (não há o que proteger).
func (c *Cifra) Cifrar(texto string) (string, error) {
	if texto == "" {
		return "", nil
	}
	out, err := c.CifrarBytes([]byte(texto), nil)
	if err != nil {
		return "", err
	}
	return PrefixoCifrado + base64.StdEncoding.EncodeToString(out), nil
}

// Decifrar desfaz Cifrar. Valores sem o prefixo são devolvidos como estão
// (compatibilidade com bancos antigos, em texto puro).
func (c *Cifra) Decifrar(valor string) (string, error) {
	if !EstaCifrado(valor) {
		return valor, nil
	}
	bruto, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(valor, PrefixoCifrado))
	if err != nil {
		return "", ErrDecifrar
	}
	claro, err := c.DecifrarBytes(bruto, nil)
	if err != nil {
		return "", err
	}
	return string(claro), nil
}

// EstaCifrado diz se o valor tem o formato de texto cifrado.
func EstaCifrado(valor string) bool {
	return strings.HasPrefix(valor, PrefixoCifrado)
}

// Parâmetros Argon2id (recomendação OWASP: m=19 MiB, t=2, p=1 como mínimo;
// usamos 64 MiB, t=3 — ainda leve para PCs básicos e celulares).
const (
	argonTempo     = 3
	argonMemoriaKB = 64 * 1024
	argonThreads   = 1
	TamanhoSal     = 16
)

// DerivaChave transforma uma senha em chave de 32 bytes com Argon2id.
func DerivaChave(senha string, sal []byte) []byte {
	return argon2.IDKey([]byte(senha), sal, argonTempo, argonMemoriaKB, argonThreads, TamanhoChave)
}

// NovoSal gera um sal aleatório.
func NovoSal() ([]byte, error) {
	sal := make([]byte, TamanhoSal)
	_, err := rand.Read(sal)
	return sal, err
}

// CifrarComSenha cifra dados com uma senha (para backups exportados).
// Formato: "v1s:" + base64(sal||nonce||ciphertext).
func CifrarComSenha(dados []byte, senha string) (string, error) {
	if senha == "" {
		return "", errors.New("senha vazia")
	}
	sal, err := NovoSal()
	if err != nil {
		return "", err
	}
	c, err := NovaCifra(DerivaChave(senha, sal))
	if err != nil {
		return "", err
	}
	out, err := c.CifrarBytes(dados, sal)
	if err != nil {
		return "", err
	}
	return "v1s:" + base64.StdEncoding.EncodeToString(append(sal, out...)), nil
}

// DecifrarComSenha desfaz CifrarComSenha.
func DecifrarComSenha(valor, senha string) ([]byte, error) {
	if !strings.HasPrefix(valor, "v1s:") {
		return nil, ErrDecifrar
	}
	bruto, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(valor, "v1s:"))
	if err != nil || len(bruto) < TamanhoSal {
		return nil, ErrDecifrar
	}
	sal := bruto[:TamanhoSal]
	c, err := NovaCifra(DerivaChave(senha, sal))
	if err != nil {
		return nil, err
	}
	return c.DecifrarBytes(bruto[TamanhoSal:], sal)
}
