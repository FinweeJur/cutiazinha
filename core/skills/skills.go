// Package skills carrega "skills" no formato SKILL.md (como no PicoClaw):
// um arquivo Markdown com frontmatter (name, description) e instruções.
//
// Skills são SÓ TEXTO: nenhum script é executado. Isso evita que uma skill
// baixada da internet rode código na sua máquina.
package skills

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed embutidas
var embutidas embed.FS

// TamanhoMaximo de um SKILL.md (64 KB).
const TamanhoMaximo = 64 * 1024

// Skill é uma habilidade carregada.
type Skill struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Conteudo  string `json:"-"`
	Origem    string `json:"origem"` // "embutida" ou "usuario"
	Ativa     bool   `json:"ativa"`
}

var nomeValido = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// NomeValido impede caminhos estranhos (../, barras etc.).
func NomeValido(nome string) bool { return nomeValido.MatchString(nome) }

// ErrFrontmatter indica SKILL.md sem cabeçalho válido.
var ErrFrontmatter = errors.New("SKILL.md sem frontmatter válido (--- name/description ---)")

// Interpreta lê o conteúdo de um SKILL.md.
func Interpreta(texto string) (Skill, error) {
	texto = strings.TrimPrefix(texto, "\ufeff")
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	if !strings.HasPrefix(texto, "---\n") {
		return Skill{}, ErrFrontmatter
	}
	resto := texto[4:]
	fim := strings.Index(resto, "\n---")
	if fim < 0 {
		return Skill{}, ErrFrontmatter
	}
	cabecalho := resto[:fim]
	corpo := strings.TrimLeft(resto[fim+4:], "\n")
	var s Skill
	for _, linha := range strings.Split(cabecalho, "\n") {
		chave, valor, ok := strings.Cut(linha, ":")
		if !ok {
			continue
		}
		valor = strings.Trim(strings.TrimSpace(valor), `"'`)
		switch strings.TrimSpace(chave) {
		case "name":
			s.Nome = valor
		case "description":
			s.Descricao = valor
		}
	}
	if !NomeValido(s.Nome) {
		return Skill{}, fmt.Errorf("nome de skill inválido: %q", s.Nome)
	}
	if len(s.Descricao) > 500 {
		s.Descricao = s.Descricao[:500]
	}
	s.Conteudo = corpo
	return s, nil
}

// Carregador junta skills embutidas e as da pasta da pessoa usuária.
type Carregador struct {
	DirUsuario string // ex.: <dados>/skills
}

// Lista devolve todas as skills, marcando as ativas.
// As da pessoa usuária substituem as embutidas de mesmo nome.
func (c Carregador) Lista(ativas map[string]bool) []Skill {
	porNome := map[string]Skill{}
	_ = fs.WalkDir(embutidas, "embutidas", func(caminho string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "SKILL.md" {
			return nil
		}
		b, err := embutidas.ReadFile(caminho)
		if err != nil {
			return nil
		}
		if s, err := Interpreta(string(b)); err == nil {
			s.Origem = "embutida"
			porNome[s.Nome] = s
		}
		return nil
	})
	if c.DirUsuario != "" {
		entradas, _ := os.ReadDir(c.DirUsuario)
		for _, e := range entradas {
			if !e.IsDir() || !NomeValido(e.Name()) {
				continue
			}
			caminho := filepath.Join(c.DirUsuario, e.Name(), "SKILL.md")
			info, err := os.Lstat(caminho)
			// Recusa links simbólicos e arquivos grandes demais.
			if err != nil || !info.Mode().IsRegular() || info.Size() > TamanhoMaximo {
				continue
			}
			b, err := os.ReadFile(caminho) // #nosec G304 -- nome validado (NomeValido) e Lstat acima
			if err != nil {
				continue
			}
			if s, err := Interpreta(string(b)); err == nil {
				s.Origem = "usuario"
				porNome[s.Nome] = s
			}
		}
	}
	lista := make([]Skill, 0, len(porNome))
	for _, s := range porNome {
		s.Ativa = ativas[s.Nome]
		lista = append(lista, s)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Nome < lista[j].Nome })
	return lista
}

// Pega busca uma skill pelo nome.
func (c Carregador) Pega(nome string) (Skill, bool) {
	if !NomeValido(nome) {
		return Skill{}, false
	}
	for _, s := range c.Lista(nil) {
		if s.Nome == nome {
			return s, true
		}
	}
	return Skill{}, false
}

// AtivasDeTexto converte "a,b,c" em conjunto.
func AtivasDeTexto(csv string) map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Split(csv, ",") {
		n = strings.TrimSpace(n)
		if NomeValido(n) {
			m[n] = true
		}
	}
	return m
}

// TextoDeAtivas converte o conjunto em "a,b,c" ordenado.
func TextoDeAtivas(m map[string]bool) string {
	var nomes []string
	for n, ok := range m {
		if ok {
			nomes = append(nomes, n)
		}
	}
	sort.Strings(nomes)
	return strings.Join(nomes, ",")
}

// BlocoPrompt monta o trecho do prompt de sistema com as skills ativas
// (conteúdo completo) e um resumo das demais.
func BlocoPrompt(lista []Skill) string {
	var ativas, outras strings.Builder
	for _, s := range lista {
		if s.Ativa {
			conteudo := s.Conteudo
			if len(conteudo) > 8000 {
				conteudo = conteudo[:8000]
			}
			fmt.Fprintf(&ativas, "\n\n## Skill ativa: %s\n%s", s.Nome, conteudo)
		} else {
			fmt.Fprintf(&outras, "\n- %s: %s", s.Nome, s.Descricao)
		}
	}
	var b strings.Builder
	if ativas.Len() > 0 {
		b.WriteString("\n\n# Skills ativas (siga estas instruções)")
		b.WriteString(ativas.String())
	}
	if outras.Len() > 0 {
		b.WriteString("\n\n# Outras skills disponíveis (use a ferramenta ler_skill se precisar)")
		b.WriteString(outras.String())
	}
	return b.String()
}
