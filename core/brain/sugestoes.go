package brain

import (
	"cutiazinha/core/i18n"
)

// Sugestao representa uma tarefa sugerida para onboarding na UI.
type Sugestao struct {
	ID          string `json:"id"`
	Icone       string `json:"icone"`
	Titulo      string `json:"titulo"`
	Descricao   string `json:"descricao"`
	Prompt      string `json:"prompt"`
}

// SugestoesPorIdioma retorna as sugestões localizadas.
func SugestoesPorIdioma(codigo string) []Sugestao {
	idioma, err := i18n.NormalizaIdioma(codigo)
	if err != nil {
		idioma = i18n.PTBR
	}
	switch idioma {
	case i18n.Espanhol:
		return sugestoesEspanhol
	default:
		return sugestoesPTBR
	}
}

var sugestoesPTBR = []Sugestao{
	{
		ID:        "resumir-pdf",
		Icone:     "📄",
		Titulo:    "Resumir um PDF",
		Descricao: "Envie um artigo ou documento e receba um resumo direto.",
		Prompt:    "Resuma o conteúdo deste documento de forma objetiva, destacando os pontos principais.",
	},
	{
		ID:        "revisar-texto",
		Icone:     "✍️",
		Titulo:    "Revisar um texto",
		Descricao: "Cole um texto e eu corrijo ortografia e clareza.",
		Prompt:    "Revise este texto melhorando ortografia, clareza, fluidez e concisão.",
	},
	{
		ID:        "criar-codigo",
		Icone:     "💻",
		Titulo:    "Criar código",
		Descricao: "Descreva o que precisa e eu gero o código.",
		Prompt:    "Escreva um código limpo e comentado para: ",
	},
	{
		ID:        "traduzir",
		Icone:     "🌐",
		Titulo:    "Traduzir",
		Descricao: "Traduza textos entre português, espanhol, inglês e mais.",
		Prompt:    "Traduza o seguinte texto de forma natural: ",
	},
	{
		ID:        "explicar-tutorial",
		Icone:     "📚",
		Titulo:    "Explicar como tutorial",
		Descricao: "Receba uma explicação passo a passo sobre qualquer assunto.",
		Prompt:    "Explique este assunto como se fosse um tutorial passo a passo para um iniciante: ",
	},
	{
		ID:        "organizar-notas",
		Icone:     "📝",
		Titulo:    "Organizar notas",
		Descricao: "Transforme anotações bagunçadas em um resumo estruturado.",
		Prompt:    "Organize estas notas em tópicos claros e hierarquicos: ",
	},
	{
		ID:        "gerar-ideias",
		Icone:     "💡",
		Titulo:    "Gerar ideias",
		Descricao: "Está travado? Eu ajudo a brainstormar opções.",
		Prompt:    "Gere ideias criativas e práticas sobre: ",
	},
	{
		ID:        "responder-email",
		Icone:     "✉️",
		Titulo:    "Responder e-mail",
		Descricao: "Cole um e-mail recebido e eu sugiro uma resposta educada.",
		Prompt:    "Escreva uma resposta educada e objetiva para este e-mail: ",
	},
}

var sugestoesEspanhol = []Sugestao{
	{
		ID:        "resumir-pdf",
		Icone:     "📄",
		Titulo:    "Resumir un PDF",
		Descricao: "Envíe un artículo o documento y reciba un resumen directo.",
		Prompt:    "Resume el contenido de este documento de forma objetiva, destacando los puntos principales.",
	},
	{
		ID:        "revisar-texto",
		Icone:     "✍️",
		Titulo:    "Revisar un texto",
		Descricao: "Pegue un texto y yo corrijo ortografía y claridad.",
		Prompt:    "Revisa este texto mejorando ortografía, claridad, fluidez y concisión.",
	},
	{
		ID:        "criar-codigo",
		Icone:     "💻",
		Titulo:    "Crear código",
		Descricao: "Describa lo que necesita y yo genero el código.",
		Prompt:    "Escribe un código limpio y comentado para: ",
	},
	{
		ID:        "traduzir",
		Icone:     "🌐",
		Titulo:    "Traducir",
		Descricao: "Traduzca textos entre español, portugués, inglés y más.",
		Prompt:    "Traduce el siguiente texto de forma natural: ",
	},
	{
		ID:        "explicar-tutorial",
		Icone:     "📚",
		Titulo:    "Explicar como tutorial",
		Descricao: "Reciba una explicación paso a paso sobre cualquier tema.",
		Prompt:    "Explica este tema como si fuera un tutorial paso a paso para un principiante: ",
	},
	{
		ID:        "organizar-notas",
		Icone:     "📝",
		Titulo:    "Organizar notas",
		Descricao: "Transforme anotaciones desordenadas en un resumen estructurado.",
		Prompt:    "Organiza estas notas en temas claros y jerárquicos: ",
	},
	{
		ID:        "gerar-ideias",
		Icone:     "💡",
		Titulo:    "Generar ideas",
		Descricao: "¿Bloqueado? Yo ayudo a generar opciones.",
		Prompt:    "Genera ideas creativas y prácticas sobre: ",
	},
	{
		ID:        "responder-email",
		Icone:     "✉️",
		Titulo:    "Responder correo",
		Descricao: "Pegue un correo recibido y yo sugiero una respuesta educada.",
		Prompt:    "Escribe una respuesta educada y objetiva para este correo: ",
	},
}
