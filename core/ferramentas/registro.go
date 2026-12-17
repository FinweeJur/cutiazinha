// Package ferramentas define as ferramentas que a IA pode pedir para usar
// (busca na web, ler página, ler skill, ferramentas MCP).
//
// Analogia: a IA é quem pede; a Cutiazinha é quem decide se entrega a
// ferramenta. Ferramentas "sensíveis" sempre passam pela sua aprovação.
package ferramentas

import (
	"context"
	"encoding/json"
	"sort"
	"sync"

	"cutiazinha/core/interfaces"
)

// Ferramenta é algo que a IA pode executar.
type Ferramenta interface {
	Def() interfaces.DefFerramenta
	// Sensivel: precisa de aprovação humana antes de rodar.
	Sensivel() bool
	Executa(ctx context.Context, argumentos json.RawMessage) (string, error)
}

// Registro guarda as ferramentas disponíveis.
type Registro struct {
	mu sync.RWMutex
	m  map[string]Ferramenta
}

// NovoRegistro cria um registro vazio.
func NovoRegistro() *Registro {
	return &Registro{m: map[string]Ferramenta{}}
}

// Adiciona registra uma ferramenta. Se o nome já existe, a primeira fica
// (uma ferramenta MCP não pode tomar o nome de outra) e devolve false.
func (r *Registro) Adiciona(f Ferramenta) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	nome := f.Def().Nome
	if _, existe := r.m[nome]; existe {
		return false
	}
	r.m[nome] = f
	return true
}

// Pega busca pelo nome.
func (r *Registro) Pega(nome string) (Ferramenta, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.m[nome]
	return f, ok
}

// Defs lista as definições (ordenadas, para o prompt ser estável).
func (r *Registro) Defs() []interfaces.DefFerramenta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]interfaces.DefFerramenta, 0, len(r.m))
	for _, f := range r.m {
		out = append(out, f.Def())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nome < out[j].Nome })
	return out
}

// Vazio diz se não há ferramentas.
func (r *Registro) Vazio() bool {
	if r == nil {
		return true
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.m) == 0
}

// Simples cria uma ferramenta a partir de uma função (útil em testes).
type Simples struct {
	D      interfaces.DefFerramenta
	Sens   bool
	Funcao func(ctx context.Context, args json.RawMessage) (string, error)
}

func (s Simples) Def() interfaces.DefFerramenta { return s.D }
func (s Simples) Sensivel() bool                { return s.Sens }
func (s Simples) Executa(ctx context.Context, args json.RawMessage) (string, error) {
	return s.Funcao(ctx, args)
}
