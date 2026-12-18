package brain

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"cutiazinha/core/interfaces"
	"cutiazinha/core/seguranca"
)

// Achado da revisão: um provedor forçado (preset/UI) furava o modo local.
func TestModoLocalIgnoraProvedorForcadoNaNuvem(t *testing.T) {
	local := &mockLLM{nome: "Casa"}
	nuvem := &mockLLM{nome: "Nuvem"}
	localM, nuvemM := marcado{local, true}, marcado{nuvem, false}
	r := NovoRoteadorTarefas(localM, nuvemM, ModoLocal)
	r.Todos = []interfaces.ILLM{localM, nuvemM}
	r.Reserva = r.Todos
	err := r.CompletaStream(context.Background(), interfaces.RequisicaoChat{Provedor: "Nuvem"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if nuvem.foiChamado || !local.foiChamado {
		t.Fatal("modo local mandou a conversa para a nuvem por causa do provedor forçado")
	}
	if got := r.Disponiveis(); len(got) != 1 || got[0].Nome() != "Casa" {
		t.Fatalf("Disponiveis no modo local: %v", got)
	}
}

func TestURLLocal(t *testing.T) {
	casos := map[string]bool{
		"":                           true, // padrão = localhost
		"http://localhost:11434":     true,
		"http://127.0.0.1:8081":      true,
		"http://[::1]:11434":         true,
		"http://192.168.0.10:11434":  true, // servidor em casa
		"https://ollama.exemplo.com": false,
		"http://8.8.8.8:11434":       false,
		"http://localhost.evil.com":  false,
	}
	for u, esperado := range casos {
		if urlLocal(u) != esperado {
			t.Errorf("urlLocal(%q) = %v, esperado %v", u, !esperado, esperado)
		}
	}
}

func TestOllamaRemotoNaoContaComoLocal(t *testing.T) {
	s, _ := NovoArmazenamentoLocal(":memory:")
	_ = s.DefineConfig("ollama_base_url", "https://ollama.exemplo.com")
	_ = s.DefineConfig("roteamento_modo", "local")
	r := MontaRoteador(s)
	for _, p := range r.Disponiveis() {
		t.Fatalf("Ollama na internet não pode valer como local: %s", p.Nome())
	}
}

func TestMigraHistoricoEmTextoPuro(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "h.db")
	antigo, _ := NovoArmazenamentoLocal(caminho) // versão sem cifra
	_ = antigo.SalvaConversa(interfaces.Conversa{ID: "c1", Titulo: "título antigo"})
	_, _ = antigo.SalvaMensagem("c1", interfaces.MensagemSalva{Papel: "user", Conteudo: "segredo antigo"})
	antigo.Fecha()

	novo, err := NovoArmazenamentoLocal(caminho, ComCifra(cifraTeste(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer novo.Fecha()
	var titulo, conteudo string
	_ = novo.DB().QueryRow(`SELECT titulo FROM conversas WHERE id='c1'`).Scan(&titulo)
	_ = novo.DB().QueryRow(`SELECT conteudo FROM mensagens LIMIT 1`).Scan(&conteudo)
	if !seguranca.EstaCifrado(titulo) || !seguranca.EstaCifrado(conteudo) {
		t.Fatalf("histórico antigo continua em texto puro: %q %q", titulo, conteudo)
	}
	msgs, _ := novo.ListaMensagens("c1")
	if len(msgs) != 1 || msgs[0].Conteudo != "segredo antigo" {
		t.Fatalf("mensagem migrada ilegível: %+v", msgs)
	}
}

func TestModoPadraoLocal(t *testing.T) {
	casos := map[string]ModoRoteamento{"": ModoLocal, "xyz": ModoLocal, " Auto ": ModoAuto, "remoto": ModoRemoto, "local": ModoLocal}
	for v, quer := range casos {
		if got := ModoDe(v); got != quer {
			t.Errorf("ModoDe(%q) = %q, quer %q", v, got, quer)
		}
	}
	if r := NovoRoteadorTarefas(nil, nil, ""); r.Modo != ModoLocal {
		t.Fatalf("modo vazio deveria ser local, veio %q", r.Modo)
	}
}

func TestModoLocalSemModeloExplicaOQueFazer(t *testing.T) {
	r := NovoRoteadorTarefas(nil, nil, ModoLocal)
	err := r.CompletaStream(context.Background(), interfaces.RequisicaoChat{}, nil)
	if err == nil || !strings.Contains(err.Error(), "Ollama") {
		t.Fatalf("erro deveria orientar a instalar um modelo local: %v", err)
	}
}

func TestModeloNuvemDoOllamaNaoContaComoLocal(t *testing.T) {
	for nome, quer := range map[string]bool{"gpt-oss:120b-cloud": true, "x:cloud": true, "llama3.2:3b": false, "cloudy:1b": false, "": false} {
		if ModeloNuvem(nome) != quer {
			t.Errorf("ModeloNuvem(%q) != %v", nome, quer)
		}
	}
	s, _ := NovoArmazenamentoLocal(":memory:")
	t.Cleanup(func() { s.Fecha() })
	_ = s.DefineConfig("ollama_base_url", "http://localhost:11434")
	_ = s.DefineConfig("modelo_local", "gpt-oss:120b-cloud")
	r := MontaRoteador(s)
	if p := r.Provedor("Ollama"); p == nil || EhLocal(p) {
		t.Fatal("Ollama com modelo -cloud não pode contar como local")
	}
}
