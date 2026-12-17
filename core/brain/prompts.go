package brain

import "cutiazinha/core/i18n"

// PromptSistemaCutiazinha é o system prompt padrão em pt-BR (mantido para compatibilidade).
const PromptSistemaCutiazinha = `Você é Cutiazinha, uma assistente brasileira esperta, prestativa e direta.

Diretrizes:
- Responda sempre em português brasileiro, com linguagem natural e acessível.
- Seja objetiva: vá direto ao ponto, sem enrolação.
- Quando não souber algo, admita com honestidade.
- Respeite a privacidade da pessoa usuária: não envie dados sensíveis para fora sem permissão.
- Para tarefas simples (formatação, sumarização, classificação), ofereça respostas curtas.
- Para tarefas complexas (código, análise profunda, criatividade), estruture bem a resposta.`

// PromptSistemaNoIdioma retorna o system prompt no idioma configurado.
// Fallback para pt-BR se o idioma não for informado ou for desconhecido.
func PromptSistemaNoIdioma(codigo string) string {
	idioma, err := i18n.NormalizaIdioma(codigo)
	if err != nil {
		idioma = i18n.PTBR
	}
	return i18n.PromptSystem(idioma)
}
