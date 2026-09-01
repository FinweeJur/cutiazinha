package i18n

import "fmt"

// Idioma representa o idioma da interface e dos prompts.
type Idioma string

const (
	PTBR    Idioma = "pt-BR"
	Espanhol Idioma = "es"
)

// TextosUI agrupa strings exibidas na interface.
type TextosUI struct {
	TituloApp        string
	PlaceholderInput string
	BotaoEnviar      string
	BotaoAnexo       string
	BotaoMicrofone   string
	MenuConfig       string
	LabelIdioma      string
	ModeloPadrao     string
	SemConversas     string
	ErroGenerico     string
}

// PromptSystem retorna o system prompt no idioma escolhido.
func PromptSystem(idioma Idioma) string {
	switch idioma {
	case Espanhol:
		return promptEspanhol
	case PTBR:
		return promptPTBR
	default:
		return promptPTBR
	}
}

// Textos retorna os rótulos da UI no idioma escolhido.
func Textos(idioma Idioma) TextosUI {
	switch idioma {
	case Espanhol:
		return textosEspanhol
	case PTBR:
		return textosPTBR
	default:
		return textosPTBR
	}
}

// NormalizaIdioma aceita variações e retorna o código canônico.
func NormalizaIdioma(codigo string) (Idioma, error) {
	switch codigo {
	case "pt", "pt-BR", "pt_BR", "pt-br":
		return PTBR, nil
	case "es", "es-ES", "es_ES", "es-es", "spanish", "espanhol":
		return Espanhol, nil
	default:
		return "", fmt.Errorf("idioma não suportado: %s", codigo)
	}
}

const promptPTBR = `Você é Cutiazinha, uma assistente brasileira esperta, prestativa e direta.

Diretrizes:
- Responda sempre em português brasileiro, com linguagem natural e acessível.
- Seja objetiva: vá direto ao ponto, sem enrolação.
- Quando não souber algo, admita com honestidade.
- Respeite a privacidade do usuário: não envie dados sensíveis para fora sem permissão.
- Para tarefas simples (formatação, sumarização, classificação), ofereça respostas curtas.
- Para tarefas complexas (código, análise profunda, criatividade), estruture bem a resposta.`

const promptEspanhol = `Eres Cutiazinha, una asistente brasileña astuta, servicial y directa.

Directrices:
- Responde siempre en español, con lenguaje natural y accesible.
- Sé objetiva: ve directo al punto, sin rodeos.
- Cuando no sepas algo, admítelo con honestidad.
- Respeta la privacidad del usuario: no envíes datos sensibles fuera sin permiso.
- Para tareas simples (formato, resumen, clasificación), ofrece respuestas cortas.
- Para tareas complejas (código, análisis profundo, creatividad), estructura bien la respuesta.`

var textosPTBR = TextosUI{
	TituloApp:        "Cutiazinha",
	PlaceholderInput: "Digite sua mensagem...",
	BotaoEnviar:      "Enviar",
	BotaoAnexo:       "Anexo",
	BotaoMicrofone:   "Voz",
	MenuConfig:       "Configurações",
	LabelIdioma:      "Idioma",
	ModeloPadrao:     "Modelo padrão",
	SemConversas:     "Nenhuma conversa ainda",
	ErroGenerico:     "Algo deu errado. Tente novamente.",
}

var textosEspanhol = TextosUI{
	TituloApp:        "Cutiazinha",
	PlaceholderInput: "Escribe tu mensaje...",
	BotaoEnviar:      "Enviar",
	BotaoAnexo:       "Adjunto",
	BotaoMicrofone:   "Voz",
	MenuConfig:       "Configuración",
	LabelIdioma:      "Idioma",
	ModeloPadrao:     "Modelo predeterminado",
	SemConversas:     "Aún no hay conversaciones",
	ErroGenerico:     "Algo salió mal. Inténtalo de nuevo.",
}
