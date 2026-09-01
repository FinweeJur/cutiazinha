package brain

import (
	"testing"
)

func TestSugestoesPTBR(t *testing.T) {
	sugs := SugestoesPorIdioma("pt-BR")
	if len(sugs) == 0 {
		t.Fatal("esperadas sugestões em pt-BR")
	}
	if sugs[0].Titulo != "Resumir um PDF" {
		t.Errorf("título inesperado: %s", sugs[0].Titulo)
	}
}

func TestSugestoesEspanhol(t *testing.T) {
	sugs := SugestoesPorIdioma("es")
	if len(sugs) == 0 {
		t.Fatal("esperadas sugestões em espanhol")
	}
	if sugs[0].Titulo != "Resumir un PDF" {
		t.Errorf("título inesperado: %s", sugs[0].Titulo)
	}
}

func TestSugestoesFallback(t *testing.T) {
	sugs := SugestoesPorIdioma("fr")
	if sugs[0].Titulo != "Resumir um PDF" {
		t.Error("fallback deveria ser pt-BR")
	}
}
