package i18n

import (
	"strings"
	"testing"
)

func TestPromptSystemPTBR(t *testing.T) {
	prompt := PromptSystem(PTBR)
	if !strings.Contains(prompt, "brasileira") {
		t.Errorf("prompt pt-BR deve mencionar 'brasileira'")
	}
}

func TestPromptSystemEspanhol(t *testing.T) {
	prompt := PromptSystem(Espanhol)
	if !strings.Contains(prompt, "brasileña") {
		t.Errorf("prompt es deve mencionar 'brasileña'")
	}
	if !strings.Contains(prompt, "español") {
		t.Errorf("prompt es deve instruir responder em espanhol")
	}
}

func TestNormalizaIdioma(t *testing.T) {
	casos := map[string]Idioma{
		"pt":       PTBR,
		"pt-BR":    PTBR,
		"pt_BR":    PTBR,
		"es":       Espanhol,
		"es-ES":    Espanhol,
		"espanhol": Espanhol,
	}
	for entrada, esperado := range casos {
		resultado, err := NormalizaIdioma(entrada)
		if err != nil {
			t.Errorf("erro inesperado para %s: %v", entrada, err)
		}
		if resultado != esperado {
			t.Errorf("para %s: esperado %s, obtido %s", entrada, esperado, resultado)
		}
	}

	if _, err := NormalizaIdioma("fr"); err == nil {
		t.Error("esperado erro para idioma não suportado")
	}
}

func TestTextosEspanhol(t *testing.T) {
	textos := Textos(Espanhol)
	if textos.BotaoEnviar != "Enviar" {
		t.Errorf("botão enviar em espanhol incorreto: %s", textos.BotaoEnviar)
	}
	if textos.PlaceholderInput != "Escribe tu mensaje..." {
		t.Errorf("placeholder em espanhol incorreto: %s", textos.PlaceholderInput)
	}
}
