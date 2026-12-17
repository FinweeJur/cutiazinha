package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInterpreta(t *testing.T) {
	s, err := Interpreta("---\nname: minha-skill\ndescription: \"Faz algo útil\"\n---\n# Corpo\nTexto")
	if err != nil || s.Nome != "minha-skill" || s.Descricao != "Faz algo útil" || !strings.HasPrefix(s.Conteudo, "# Corpo") {
		t.Fatalf("interpretação errada: %+v %v", s, err)
	}
	ruins := []string{
		"sem frontmatter",
		"---\nname: x\n", // sem fechamento
		"---\nname: ../../etc\ndescription: x\n---\n", // nome perigoso
		"---\nname: Maiuscula\n---\n",
	}
	for _, r := range ruins {
		if _, err := Interpreta(r); err == nil {
			t.Errorf("deveria falhar: %q", r)
		}
	}
	if _, err := Interpreta("\ufeff---\r\nname: crlf\r\ndescription: ok\r\n---\r\ncorpo"); err != nil {
		t.Errorf("BOM/CRLF deveriam ser aceitos: %v", err)
	}
}

func TestEmbutidasEUsuario(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "minha"), 0o700)
	os.WriteFile(filepath.Join(dir, "minha", "SKILL.md"), []byte("---\nname: minha\ndescription: d\n---\nx"), 0o600)
	// Sobrescreve uma embutida.
	os.MkdirAll(filepath.Join(dir, "revisao-texto"), 0o700)
	os.WriteFile(filepath.Join(dir, "revisao-texto", "SKILL.md"), []byte("---\nname: revisao-texto\ndescription: minha versão\n---\ny"), 0o600)
	// Arquivo grande demais é ignorado.
	os.MkdirAll(filepath.Join(dir, "gigante"), 0o700)
	os.WriteFile(filepath.Join(dir, "gigante", "SKILL.md"), []byte("---\nname: gigante\ndescription: d\n---\n"+strings.Repeat("a", TamanhoMaximo)), 0o600)

	c := Carregador{DirUsuario: dir}
	lista := c.Lista(map[string]bool{"minha": true})
	nomes := map[string]Skill{}
	for _, s := range lista {
		nomes[s.Nome] = s
	}
	for _, n := range []string{"linguagem-simples", "revisao-texto", "resumo-acessivel", "descricao-imagem", "educacao-popular", "minha"} {
		if _, ok := nomes[n]; !ok {
			t.Errorf("skill %s ausente", n)
		}
	}
	if _, ok := nomes["gigante"]; ok {
		t.Error("skill gigante deveria ser ignorada")
	}
	if nomes["revisao-texto"].Origem != "usuario" {
		t.Error("skill do usuário deveria substituir a embutida")
	}
	if !nomes["minha"].Ativa || nomes["linguagem-simples"].Ativa {
		t.Error("marcação de ativas errada")
	}
	bloco := BlocoPrompt(lista)
	if !strings.Contains(bloco, "Skill ativa: minha") || !strings.Contains(bloco, "- linguagem-simples:") {
		t.Errorf("bloco do prompt: %s", bloco)
	}
}

func TestAtivasTexto(t *testing.T) {
	m := AtivasDeTexto(" b, a ,../x,")
	if TextoDeAtivas(m) != "a,b" {
		t.Fatalf("got %q", TextoDeAtivas(m))
	}
}

func FuzzInterpreta(f *testing.F) {
	f.Add("---\nname: a\ndescription: b\n---\nc")
	f.Add("---\n---")
	f.Fuzz(func(t *testing.T, s string) {
		sk, err := Interpreta(s)
		if err == nil && !NomeValido(sk.Nome) {
			t.Fatalf("nome inválido aceito: %q", sk.Nome)
		}
	})
}
