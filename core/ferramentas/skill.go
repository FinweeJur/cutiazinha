package ferramentas

import (
	"context"
	"encoding/json"
	"fmt"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/skills"
)

// LerSkill deixa a IA consultar uma skill disponível sob demanda.
type LerSkill struct {
	Carregador skills.Carregador
}

func (l LerSkill) Def() interfaces.DefFerramenta {
	return interfaces.DefFerramenta{
		Nome:       "ler_skill",
		Descricao:  "Lê as instruções completas de uma skill disponível pelo nome.",
		Parametros: json.RawMessage(`{"type":"object","properties":{"nome":{"type":"string"}},"required":["nome"]}`),
	}
}

func (l LerSkill) Sensivel() bool { return false }

func (l LerSkill) Executa(_ context.Context, args json.RawMessage) (string, error) {
	var p struct {
		Nome string `json:"nome"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return "", err
	}
	s, ok := l.Carregador.Pega(p.Nome)
	if !ok {
		return "", fmt.Errorf("skill %q não encontrada", p.Nome)
	}
	return s.Conteudo, nil
}
