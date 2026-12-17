package brain

import "cutiazinha/core/i18n"

// PromptSistemaNoIdioma retorna o system prompt no idioma configurado.
// Fallback para pt-BR se o idioma não for informado ou for desconhecido.
func PromptSistemaNoIdioma(codigo string) string {
	idioma, err := i18n.NormalizaIdioma(codigo)
	if err != nil {
		idioma = i18n.PTBR
	}
	return i18n.PromptSystem(idioma)
}
