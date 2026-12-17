package brain

import (
	"net"
	"net/url"
	"os"
	"strings"

	"cutiazinha/adapters/llm"
	"cutiazinha/adapters/llm/deepseek"
	"cutiazinha/adapters/llm/generic"
	"cutiazinha/adapters/llm/llamacpp"
	"cutiazinha/adapters/llm/maritaca"
	"cutiazinha/adapters/llm/ollama"
	"cutiazinha/core/interfaces"
)

// Localizavel é implementado por provedores que sabem se rodam na máquina.
type Localizavel interface {
	Local() bool
}

// provedorMarcado embrulha um provedor dizendo se ele é local.
type provedorMarcado struct {
	interfaces.ILLM
	local bool
}

func (p provedorMarcado) Local() bool { return p.local }

// EhLocal diz se o provedor roda na própria máquina (dados não saem dela).
func EhLocal(p interfaces.ILLM) bool {
	if l, ok := p.(Localizavel); ok {
		return l.Local()
	}
	return false
}

// urlLocal diz se a URL aponta para a própria máquina.
func urlLocal(bruta string) bool {
	u, err := url.Parse(bruta)
	if err != nil {
		return false
	}
	h := u.Hostname()
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// MontaRoteador lê as configs e instancia os provedores disponíveis.
// É usada pelo core (web) e pelo app desktop (Wails) — uma fonte só.
//
// Ordem padrão da cadeia de fallback: LOCAL primeiro (soberania digital),
// depois os remotos configurados.
func MontaRoteador(storage interfaces.IStorage) *RoteadorTarefas {
	configs, _ := storage.ListaConfigs()

	var locais, remotos []interfaces.ILLM

	if os.Getenv("CUTIAZINHA_MOCK") == "1" {
		// Modo demonstração/testes: dois provedores falsos, sem rede.
		demoLocal := llm.NovoMockLLM("Demo local")
		demoRemoto := llm.NovoMockLLM("Demo remoto")
		locais = append(locais, provedorMarcado{demoLocal, true})
		remotos = append(remotos, provedorMarcado{demoRemoto, false})
	} else {
		locais = append(locais, provedorMarcado{ollama.Novo(configs["ollama_base_url"], configs["modelo_local"]), true})
		if u := configs["llamacpp_base_url"]; u != "" {
			locais = append(locais, provedorMarcado{llamacpp.Novo(u, configs["modelo_llamacpp"]), true})
		}
		if k := configs["maritaca_api_key"]; k != "" {
			modelo := ""
			if configs["provedor_remoto"] == "maritaca" {
				modelo = configs["modelo_remoto"]
			}
			remotos = append(remotos, provedorMarcado{maritaca.Novo(k, modelo), false})
		}
		if k := configs["deepseek_api_key"]; k != "" {
			modelo := ""
			if configs["provedor_remoto"] == "" || configs["provedor_remoto"] == "deepseek" {
				modelo = configs["modelo_remoto"]
			}
			remotos = append(remotos, provedorMarcado{deepseek.Novo(k, modelo), false})
		}
		if u := configs["generico_base_url"]; u != "" {
			nome := configs["generico_nome"]
			if nome == "" {
				nome = "Personalizado"
			}
			p := generic.Novo(u, configs["generico_api_key"], configs["modelo_generico"], nome)
			if urlLocal(u) {
				locais = append(locais, provedorMarcado{p, true})
			} else {
				remotos = append(remotos, provedorMarcado{p, false})
			}
		}
	}

	var local, remoto interfaces.ILLM
	if len(locais) > 0 {
		local = locais[0]
		if pl := configs["provedor_local"]; pl != "" {
			for _, p := range locais {
				if strings.EqualFold(p.Nome(), pl) {
					local = p
				}
			}
		}
	}
	if len(remotos) > 0 {
		remoto = remotos[0]
		if pr := configs["provedor_remoto"]; pr != "" {
			for _, p := range remotos {
				if strings.EqualFold(p.Nome(), pr) {
					remoto = p
				}
			}
		}
	}

	modo := ModoRoteamento(configs["roteamento_modo"])
	if modo != ModoLocal && modo != ModoRemoto {
		modo = ModoAuto
	}
	r := NovoRoteadorTarefas(local, remoto, modo)
	todos := append(append([]interfaces.ILLM{}, locais...), remotos...)
	r.Todos = todos

	// Cadeia de fallback: configurável ("Ollama,DeepSeek") ou local primeiro.
	if cadeia := strings.TrimSpace(configs["cadeia_fallback"]); cadeia != "" {
		for _, nome := range strings.Split(cadeia, ",") {
			if p := r.Provedor(strings.TrimSpace(nome)); p != nil {
				r.Reserva = append(r.Reserva, p)
			}
		}
	} else {
		r.Reserva = todos
	}
	if configs["fallback_ativo"] == "0" {
		r.Reserva = nil
	}
	return r
}
