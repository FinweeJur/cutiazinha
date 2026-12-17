package seguranca

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// ChaveSecreta diz se uma chave de configuração guarda um segredo
// (e, por isso, deve ser cifrada no banco e mascarada na API).
func ChaveSecreta(chave string) bool {
	c := strings.ToLower(chave)
	for _, suf := range []string{"_api_key", "_token", "_senha", "_secret", "_password"} {
		if strings.HasSuffix(c, suf) {
			return true
		}
	}
	return c == "mcp_servidores"
}

// MarcaMascara é o início de um valor mascarado. Se a UI devolver um valor
// que começa assim, significa "não mudou".
const MarcaMascara = "••••"

// Mascara esconde um segredo, mostrando só os 4 últimos caracteres.
func Mascara(valor string) string {
	if valor == "" {
		return ""
	}
	n := utf8.RuneCountInString(valor)
	if n <= 8 {
		return MarcaMascara
	}
	r := []rune(valor)
	return MarcaMascara + string(r[n-4:])
}

// EMascara diz se o valor é uma máscara (não deve sobrescrever o segredo).
func EMascara(valor string) bool {
	return strings.HasPrefix(valor, MarcaMascara)
}

var padroesSegredo = []*regexp.Regexp{
	regexp.MustCompile(`(?i)bearer\s+[a-z0-9._\-]{8,}`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9_\-]{8,}`),
	regexp.MustCompile(`(?i)(api[_-]?key|token|senha|password)["'=:\s]+[A-Za-z0-9._\-]{8,}`),
}

// Redige remove segredos conhecidos e padrões comuns (sk-..., Bearer ...)
// de um texto antes de ir para log ou para a tela.
func Redige(texto string, segredos ...string) string {
	for _, s := range segredos {
		if len(s) >= 6 {
			texto = strings.ReplaceAll(texto, s, "[REDIGIDO]")
		}
	}
	for _, p := range padroesSegredo {
		texto = p.ReplaceAllString(texto, "[REDIGIDO]")
	}
	return texto
}

// CortaUTF8 limita o texto a no máximo n bytes sem quebrar um caractere UTF-8.
func CortaUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
