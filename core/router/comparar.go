package router

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

// comparacao guarda quem é quem na comparação anônima (A, B, C...).
type comparacao struct {
	participantes map[string]string // rótulo -> nome do provedor
	criada        time.Time
	votada        bool
	mu            sync.Mutex
}

var rotulos = []string{"A", "B", "C"}

func embaralha[T any](lista []T) {
	for i := len(lista) - 1; i > 0; i-- {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		j := int(n.Int64())
		lista[i], lista[j] = lista[j], lista[i]
	}
}

// limpaComparacoes remove comparações antigas (sem voto) da memória.
func (s *Servidor) limpaComparacoes() {
	s.comparacoes.Range(func(k, v any) bool {
		if time.Since(v.(*comparacao).criada) > time.Hour {
			s.comparacoes.Delete(k)
		}
		return true
	})
}

// comparar manda o mesmo pedido para 2 ou 3 provedores ao mesmo tempo, com
// nomes escondidos (A/B/C). Ideia do "Compare" do Odysseus.
func (s *Servidor) comparar(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Prompt     string   `json:"prompt"`
		Provedores []string `json:"provedores"`
	}
	if err := lerJSON(w, r, 256<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	body.Prompt = strings.TrimSpace(body.Prompt)
	if body.Prompt == "" {
		responderErro(w, http.StatusBadRequest, errors.New("escreva o que você quer comparar"))
		return
	}
	ro := s.roteador.Load()
	if ro == nil {
		responderErro(w, http.StatusServiceUnavailable, errSemProvedor)
		return
	}
	var escolhidos []interfaces.ILLM
	if len(body.Provedores) > 0 {
		for _, n := range body.Provedores {
			if p := ro.Provedor(n); p != nil && ro.Permitido(p) && !slices.Contains(escolhidos, p) {
				escolhidos = append(escolhidos, p)
			}
		}
	} else {
		escolhidos = append(escolhidos, ro.Disponiveis()...)
	}
	if len(escolhidos) < 2 {
		responderErro(w, http.StatusBadRequest, errors.New("é preciso ter pelo menos 2 provedores disponíveis para comparar (no modo Sempre no computador, só os locais contam)"))
		return
	}
	embaralha(escolhidos)
	if len(escolhidos) > len(rotulos) {
		escolhidos = escolhidos[:len(rotulos)]
	}

	s.limpaComparacoes()
	comp := &comparacao{participantes: map[string]string{}, criada: time.Now()}
	usados := rotulos[:len(escolhidos)]
	for i, p := range escolhidos {
		comp.participantes[usados[i]] = p.Nome()
	}
	id := seguranca.GeraID()
	s.comparacoes.Store(id, comp)

	configs, _ := s.storage.ListaConfigs()
	sistema := PromptSistema(configs, nil, nil)

	sse, ok := novoEscritorSSE(w)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}
	_ = sse.Envia("comparacao", map[string]any{"id": id, "rotulos": usados})

	ctx := r.Context()
	var wg sync.WaitGroup
	for i, p := range escolhidos {
		rotulo := usados[i]
		wg.Add(1)
		go func(rotulo string, p interfaces.ILLM) {
			defer wg.Done()
			req := interfaces.RequisicaoChat{Mensagens: []interfaces.Mensagem{
				{Papel: "system", Conteudo: sistema},
				{Papel: "user", Conteudo: body.Prompt},
			}}
			err := p.CompletaStream(ctx, req, func(ev interfaces.Evento) error {
				switch ev.Tipo {
				case interfaces.EventoDelta:
					return sse.Envia("delta", map[string]string{"rotulo": rotulo, "texto": ev.Texto})
				case interfaces.EventoUso:
					return sse.Envia("uso", map[string]any{"rotulo": rotulo, "uso": ev.Uso})
				}
				return nil
			})
			if err != nil {
				if ctx.Err() == nil {
					_ = sse.Envia("erro", map[string]string{
						"rotulo":   rotulo,
						"mensagem": "Este participante não conseguiu responder. " + seguranca.Redige(err.Error(), segredosDe(configs)...),
					})
				}
				return
			}
			_ = sse.Envia("fim", map[string]string{"rotulo": rotulo})
		}(rotulo, p)
	}
	wg.Wait()
	_ = sse.Envia("concluido", map[string]string{"id": id})
}

// votar registra o voto e revela quem era quem.
func (s *Servidor) votar(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Rotulo string `json:"rotulo"` // "A", "B", "C" ou "empate"
	}
	if err := lerJSON(w, r, 4<<10, &body); err != nil {
		responderErro(w, http.StatusBadRequest, err)
		return
	}
	id := r.PathValue("id")
	v, ok := s.comparacoes.Load(id)
	if !ok {
		responderErro(w, http.StatusNotFound, errors.New("comparação não encontrada ou expirada"))
		return
	}
	comp := v.(*comparacao)
	comp.mu.Lock()
	defer comp.mu.Unlock()
	if comp.votada {
		responderErro(w, http.StatusConflict, errors.New("esta comparação já recebeu um voto"))
		return
	}
	vencedor := "empate"
	if body.Rotulo != "empate" {
		nome, ok := comp.participantes[body.Rotulo]
		if !ok {
			responderErro(w, http.StatusBadRequest, errors.New("não reconheci esse voto: escolha A, B, C ou empate"))
			return
		}
		vencedor = nome
	}
	nomes := make([]string, 0, len(comp.participantes))
	for _, n := range comp.participantes {
		nomes = append(nomes, n)
	}
	if err := s.storage.RegistraVoto(id, vencedor, nomes); err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	comp.votada = true
	responderJSON(w, http.StatusOK, map[string]any{"vencedor": vencedor, "revelacao": comp.participantes})
}

func (s *Servidor) placar(w http.ResponseWriter, r *http.Request) {
	p, err := s.storage.PlacarComparacoes()
	if err != nil {
		responderErro(w, http.StatusInternalServerError, err)
		return
	}
	responderJSON(w, http.StatusOK, p)
}
