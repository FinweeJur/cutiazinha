package router

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"cutiazinha/core/seguranca"
)

// cabecalhosSeguranca adiciona cabeçalhos que endurecem o navegador.
func cabecalhosSeguranca(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=(self)")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func recuperaPanico(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				log.Printf("pânico em %q: %v\n%s", r.URL.Path, v, debug.Stack()) // #nosec G706 -- caminho entre aspas (%q)
				http.Error(w, "algo não funcionou aqui dentro; tente de novo e, se continuar, reinicie o app", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// validaHost bloqueia DNS rebinding: um site malicioso que aponta o próprio
// domínio para 127.0.0.1 chega aqui com Host "site-malicioso.com".
func (s *Servidor) validaHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostPermitido(r.Host) {
			http.Error(w, "host não permitido", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Servidor) hostPermitido(hostPorta string) bool {
	host := hostPorta
	if h, _, err := net.SplitHostPort(hostPorta); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	for _, h := range s.op.Hosts {
		if h == "*" || strings.EqualFold(h, host) {
			return true
		}
	}
	if host == "localhost" || host == "wails.localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// cors libera só as origens conhecidas (UI do Vite e Wails).
func (s *Servidor) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origem := r.Header.Get("Origin")
		if origem != "" {
			if !s.origemPermitida(origem, r.Host) {
				http.Error(w, "origem não permitida", http.StatusForbidden)
				return
			}
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origem)
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Servidor) origemPermitida(origem, host string) bool {
	// Mesma origem (UI servida pelo próprio core).
	if origem == "http://"+host || origem == "https://"+host {
		return true
	}
	for _, o := range s.op.Origens {
		if strings.EqualFold(o, origem) {
			return true
		}
	}
	return false
}

// autenticacao exige o token em todas as rotas /api, menos /api/health.
func (s *Servidor) autenticacao(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.op.SemAutenticacao || !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}
		token, temBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !temBearer || !seguranca.TokensIguais(token, s.op.Token) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="cutiazinha"`)
			responderJSON(w, http.StatusUnauthorized, map[string]string{
				"erro": "não foi possível confirmar esta sessão: abra o endereço mostrado no terminal (com #token=) ou reinicie o app",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- limite de taxa (balde de fichas por IP) --------------------------------

type balde struct {
	fichas float64
	visto  time.Time
}

type limitador struct {
	mu     sync.Mutex
	taxa   float64
	rajada float64
	baldes map[string]*balde
	limpo  time.Time
}

func novoLimitador(taxa float64, rajada int) *limitador {
	return &limitador{taxa: taxa, rajada: float64(rajada), baldes: map[string]*balde{}, limpo: time.Now()}
}

func (l *limitador) permite(chave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	agora := time.Now()
	if agora.Sub(l.limpo) > time.Minute {
		for k, b := range l.baldes {
			if agora.Sub(b.visto) > 5*time.Minute {
				delete(l.baldes, k)
			}
		}
		l.limpo = agora
	}
	b := l.baldes[chave]
	if b == nil {
		b = &balde{fichas: l.rajada, visto: agora}
		l.baldes[chave] = b
	}
	b.fichas += agora.Sub(b.visto).Seconds() * l.taxa
	if b.fichas > l.rajada {
		b.fichas = l.rajada
	}
	b.visto = agora
	if b.fichas < 1 {
		return false
	}
	b.fichas--
	return true
}

func (s *Servidor) limitaTaxa(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && !s.limitador.permite(ip) {
			w.Header().Set("Retry-After", "1")
			responderJSON(w, http.StatusTooManyRequests, map[string]string{"erro": "muitas requisições; aguarde um instante"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- interface web estática -------------------------------------------------

const cspUI = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; media-src 'self' blob:; " +
	"frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'"

const cspUIVLibras = "default-src 'self'; script-src 'self' https://vlibras.gov.br https://*.vlibras.gov.br 'unsafe-eval'; " +
	"style-src 'self' 'unsafe-inline' https://vlibras.gov.br https://*.vlibras.gov.br; " +
	"img-src 'self' data: blob: https://vlibras.gov.br https://*.vlibras.gov.br; font-src 'self' https://vlibras.gov.br https://*.vlibras.gov.br; " +
	"connect-src 'self' https://vlibras.gov.br https://*.vlibras.gov.br; media-src 'self' blob:; worker-src 'self' blob:; " +
	"frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'"

func (s *Servidor) arquivosUI() http.Handler {
	raiz, _ := filepath.Abs(s.op.DirUI)
	fs := http.FileServer(http.Dir(raiz))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		csp := cspUI
		if v, err := s.storage.PegaConfig("vlibras_ativo"); err == nil && v == "1" {
			csp = cspUIVLibras
		}
		w.Header().Set("Content-Security-Policy", csp)
		// http.Dir.Open já recusa "../" e caminhos fora da raiz.
		f, err := http.Dir(raiz).Open(r.URL.Path)
		var info os.FileInfo
		if err == nil {
			info, err = f.Stat()
			_ = f.Close()
		}
		if err != nil || info.IsDir() && r.URL.Path != "/" {
			// SPA: rotas desconhecidas devolvem o index.html.
			http.ServeFile(w, r, filepath.Join(raiz, "index.html"))
			return
		}
		fs.ServeHTTP(w, r)
	})
}
