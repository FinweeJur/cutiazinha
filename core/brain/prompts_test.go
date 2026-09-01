package brain

import (
	"strings"
	"testing"
)

func TestPromptSistemaNoIdiomaPTBR(t *testing.T) {
	p := PromptSistemaNoIdioma("pt-BR")
	if !strings.Contains(p, "brasileira") {
		t.Errorf("prompt deve ser pt-BR")
	}
}

func TestPromptSistemaNoIdiomaEspanhol(t *testing.T) {
	p := PromptSistemaNoIdioma("es")
	if !strings.Contains(p, "español") {
		t.Errorf("prompt deve ser espanhol")
	}
}

func TestPromptSistemaNoIdiomaFallback(t *testing.T) {
	p := PromptSistemaNoIdioma("fr")
	if !strings.Contains(p, "brasileira") {
		t.Errorf("fallback deve ser pt-BR")
	}
}
