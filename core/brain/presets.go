package brain

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

// Preset é um "jeito de conversar" salvo: prompt, temperatura, provedor e skills.
type Preset struct {
	ID            string  `json:"id"`
	Nome          string  `json:"nome"`
	Descricao     string  `json:"descricao"`
	PromptSistema string  `json:"promptSistema"`
	Temperatura   float64 `json:"temperatura"`
	Provedor      string  `json:"provedor"`
	Skills        string  `json:"skills"`
	Embutido      bool    `json:"embutido"`
}

// PresetsEmbutidos vêm com o app (em PT-BR).
var PresetsEmbutidos = []Preset{
	{
		ID: "linguagem-simples", Nome: "Linguagem simples", Embutido: true,
		Descricao:     "Respostas curtas, claras e sem jargão.",
		PromptSistema: "Responda sempre em Linguagem Simples: frases curtas, palavras do dia a dia, explique termos técnicos.",
		Temperatura:   0.4, Skills: "linguagem-simples",
	},
	{
		ID: "revisao", Nome: "Revisão de texto", Embutido: true,
		Descricao:     "Corrige e explica as mudanças, com sugestões inclusivas.",
		PromptSistema: "Você é uma revisora cuidadosa de português brasileiro.",
		Temperatura:   0.2, Skills: "revisao-texto",
	},
	{
		ID: "estudos", Nome: "Estudos (educação popular)", Embutido: true,
		Descricao:     "Ensina com diálogo, exemplos do cotidiano e perguntas geradoras.",
		PromptSistema: "Ensine como uma educadora popular inspirada em Paulo Freire.",
		Temperatura:   0.7, Skills: "educacao-popular",
	},
	{
		ID: "programacao", Nome: "Programação", Embutido: true,
		Descricao:     "Código explicado passo a passo, preferindo software livre.",
		PromptSistema: "Ajude com programação. Explique o raciocínio, mostre código completo e prefira bibliotecas de código aberto.",
		Temperatura:   0.2,
	},
	{
		ID: "acessibilidade", Nome: "Acessibilidade", Embutido: true,
		Descricao:     "Texto alternativo, audiodescrição e revisão para leitores de tela.",
		PromptSistema: "Você é especialista em acessibilidade digital (WCAG 2.2, eMAG, LBI).",
		Temperatura:   0.3, Skills: "descricao-imagem,resumo-acessivel",
	},
}

// ListaPresets devolve os embutidos + os da pessoa usuária.
func (a *ArmazenamentoLocal) ListaPresets() ([]Preset, error) {
	lista := append([]Preset{}, PresetsEmbutidos...)
	rows, err := a.db.Query(`SELECT id, nome, descricao, prompt_sistema, temperatura, provedor, skills FROM presets ORDER BY nome`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Preset
		if err := rows.Scan(&p.ID, &p.Nome, &p.Descricao, &p.PromptSistema, &p.Temperatura, &p.Provedor, &p.Skills); err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, rows.Err()
}

// PegaPreset busca um preset (embutido ou salvo).
func (a *ArmazenamentoLocal) PegaPreset(id string) (Preset, error) {
	for _, p := range PresetsEmbutidos {
		if p.ID == id {
			return p, nil
		}
	}
	var p Preset
	err := a.db.QueryRow(`SELECT id, nome, descricao, prompt_sistema, temperatura, provedor, skills FROM presets WHERE id = ?`, id).
		Scan(&p.ID, &p.Nome, &p.Descricao, &p.PromptSistema, &p.Temperatura, &p.Provedor, &p.Skills)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNaoEncontrado
	}
	return p, err
}

// ValidaPreset limita tamanhos e valores.
func ValidaPreset(p *Preset) error {
	p.Nome = strings.TrimSpace(p.Nome)
	if p.Nome == "" || utf8.RuneCountInString(p.Nome) > 80 {
		return errors.New("o nome deve ter de 1 a 80 caracteres")
	}
	if len(p.PromptSistema) > 16000 || len(p.Descricao) > 500 {
		return errors.New("texto do preset grande demais")
	}
	if p.Temperatura < 0 || p.Temperatura > 2 {
		return errors.New("a temperatura deve ficar entre 0 e 2")
	}
	for _, e := range PresetsEmbutidos {
		if e.ID == p.ID {
			return errors.New("presets embutidos não podem ser alterados")
		}
	}
	return nil
}

// SalvaPreset cria ou atualiza um preset da pessoa usuária.
func (a *ArmazenamentoLocal) SalvaPreset(p Preset) error {
	if err := ValidaPreset(&p); err != nil {
		return err
	}
	_, err := a.db.Exec(`INSERT INTO presets (id, nome, descricao, prompt_sistema, temperatura, provedor, skills)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET nome=excluded.nome, descricao=excluded.descricao,
		prompt_sistema=excluded.prompt_sistema, temperatura=excluded.temperatura,
		provedor=excluded.provedor, skills=excluded.skills`,
		p.ID, p.Nome, p.Descricao, p.PromptSistema, p.Temperatura, p.Provedor, p.Skills)
	return err
}

// ApagaPreset remove um preset da pessoa usuária.
func (a *ArmazenamentoLocal) ApagaPreset(id string) error {
	res, err := a.db.Exec(`DELETE FROM presets WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// Placar é a contagem de vitórias por provedor no modo Comparar.
type Placar struct {
	Provedor string `json:"provedor"`
	Vitorias int    `json:"vitorias"`
	Disputas int    `json:"disputas"`
}

// RegistraVoto salva o resultado de uma comparação.
func (a *ArmazenamentoLocal) RegistraVoto(comparacaoID, vencedor string, participantes []string) error {
	_, err := a.db.Exec(`INSERT INTO votos (comparacao_id, vencedor, participantes) VALUES (?, ?, ?)`,
		comparacaoID, vencedor, strings.Join(participantes, ","))
	return err
}

// PlacarComparacoes soma vitórias e disputas por provedor.
func (a *ArmazenamentoLocal) PlacarComparacoes() ([]Placar, error) {
	rows, err := a.db.Query(`SELECT vencedor, participantes FROM votos`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]*Placar{}
	pega := func(n string) *Placar {
		if m[n] == nil {
			m[n] = &Placar{Provedor: n}
		}
		return m[n]
	}
	for rows.Next() {
		var v, ps string
		if err := rows.Scan(&v, &ps); err != nil {
			return nil, err
		}
		for _, p := range strings.Split(ps, ",") {
			if p != "" {
				pega(p).Disputas++
			}
		}
		if v != "" && v != "empate" {
			pega(v).Vitorias++
		}
	}
	out := make([]Placar, 0, len(m))
	for _, p := range m {
		out = append(out, *p)
	}
	return out, rows.Err()
}
