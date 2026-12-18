// Package router expõe a API HTTP + SSE do core.
//
// Segurança (defesa em camadas):
//  1. Escuta só em 127.0.0.1 por padrão.
//  2. Exige um token de sessão (Authorization: Bearer) em /api/*.
//  3. Confere Host (contra DNS rebinding) e Origin (CORS estrito).
//  4. Limita tamanho de corpo, taxa de requisições e tempo de cabeçalho.
//  5. Nunca devolve segredos: chaves de API saem mascaradas.
package router

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"cutiazinha/core/brain"
	"cutiazinha/core/interfaces"
	"cutiazinha/core/mcp"
	"cutiazinha/core/seguranca"
	"cutiazinha/core/skills"
)

// Opcoes configura o servidor.
type Opcoes struct {
	// Token exigido nas rotas /api (vazio = gera um aleatório).
	Token string
	// SemAutenticacao desliga o token (só para testes!).
	SemAutenticacao bool
	// Origens permitidas no CORS (ex.: http://localhost:5173, wails://wails).
	Origens []string
	// Hosts aceitos no cabeçalho Host. Vazio = só nomes de loopback.
	// Use []string{"*"} para aceitar qualquer (quando exposto na rede, com token).
	Hosts []string
	// DirDados é a pasta de dados (skills da pessoa usuária ficam em DirDados/skills).
	DirDados string
	// DirUI, se definido, serve a interface web estática (ui-shared/dist).
	DirUI string
	// Montador constrói o roteador de LLMs a partir das configs.
	Montador func(interfaces.IStorage) *brain.RoteadorTarefas
	// LimiteTaxa: requisições por segundo por IP (0 = padrão 20).
	LimiteTaxa float64
}

// OrigensPadrao cobre a UI em desenvolvimento (Vite) e o Wails.
var OrigensPadrao = []string{
	"http://localhost:5173", "http://127.0.0.1:5173",
	"http://localhost:4173", "http://127.0.0.1:4173",
	"wails://wails", "wails://wails.localhost", "http://wails.localhost",
}

// Servidor agrupa as dependências do roteador.
type Servidor struct {
	storage  *brain.ArmazenamentoLocal
	op       Opcoes
	roteador atomic.Pointer[brain.RoteadorTarefas]
	skills   skills.Carregador
	mcp      *mcp.Gerenciador

	aprovacoes  sync.Map // id -> chan bool
	comparacoes sync.Map // id -> *comparacao
	limitador   *limitador
	recarregaMu sync.Mutex
	baixando    atomic.Bool // um download de modelo por vez
	mcpMu       sync.Mutex
}

// NovoServidor cria o servidor com as dependências injetadas.
func NovoServidor(storage *brain.ArmazenamentoLocal, op Opcoes) *Servidor {
	if op.Token == "" && !op.SemAutenticacao {
		t, err := seguranca.GeraToken()
		if err != nil {
			panic(err)
		}
		op.Token = t
	}
	if op.Origens == nil {
		op.Origens = OrigensPadrao
	}
	if op.Montador == nil {
		op.Montador = brain.MontaRoteador
	}
	if op.LimiteTaxa <= 0 {
		op.LimiteTaxa = 20
	}
	s := &Servidor{
		storage:   storage,
		op:        op,
		mcp:       mcp.NovoGerenciador(),
		limitador: novoLimitador(op.LimiteTaxa, int(op.LimiteTaxa*3)),
	}
	if op.DirDados != "" {
		s.skills.DirUsuario = filepath.Join(op.DirDados, "skills")
	}
	s.roteador.Store(op.Montador(storage))
	return s
}

// Token devolve o token de sessão (para mostrar no terminal ou entregar ao Wails).
func (s *Servidor) Token() string { return s.op.Token }

// Roteador atual (pode ser trocado quando a config muda).
func (s *Servidor) Roteador() *brain.RoteadorTarefas { return s.roteador.Load() }

// Recarrega reconstrói os provedores de IA a partir das configs.
func (s *Servidor) Recarrega(_ context.Context) {
	s.recarregaMu.Lock()
	defer s.recarregaMu.Unlock()
	s.roteador.Store(s.op.Montador(s.storage))
}

// RecarregaMCP reconecta os servidores MCP ativos (pode demorar alguns segundos).
func (s *Servidor) RecarregaMCP(ctx context.Context) {
	s.mcpMu.Lock()
	defer s.mcpMu.Unlock()
	lista, err := s.servidoresMCP()
	if err != nil {
		log.Printf("mcp: configuração inválida: %q", err.Error()) // #nosec G706
		return
	}
	s.mcp.Aplica(ctx, lista)
}

// Fecha encerra conexões MCP abertas.
func (s *Servidor) Fecha() { s.mcp.Fecha() }

// Rotas registra todas as rotas e aplica os middlewares de segurança.
func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)

	mux.HandleFunc("GET /api/config", s.listarConfig)
	mux.HandleFunc("POST /api/config", s.salvarConfig)
	mux.HandleFunc("DELETE /api/config/{chave}", s.removerConfig)

	mux.HandleFunc("POST /api/chat/stream", s.chatStream)
	mux.HandleFunc("POST /api/aprovacao/{id}", s.responderAprovacao)

	mux.HandleFunc("GET /api/conversas", s.listarConversas)
	mux.HandleFunc("POST /api/conversas", s.criarConversa)
	mux.HandleFunc("GET /api/conversas/{id}", s.pegarConversa)
	mux.HandleFunc("PATCH /api/conversas/{id}", s.renomearConversa)
	mux.HandleFunc("DELETE /api/conversas/{id}", s.apagarConversa)
	mux.HandleFunc("GET /api/conversas/{id}/mensagens", s.listarMensagens)
	mux.HandleFunc("POST /api/exportar", s.exportar)
	mux.HandleFunc("POST /api/importar", s.importar)

	mux.HandleFunc("POST /api/comparar", s.comparar)
	mux.HandleFunc("POST /api/comparar/{id}/voto", s.votar)
	mux.HandleFunc("GET /api/comparar/placar", s.placar)

	mux.HandleFunc("GET /api/presets", s.listarPresets)
	mux.HandleFunc("POST /api/presets", s.salvarPreset)
	mux.HandleFunc("DELETE /api/presets/{id}", s.apagarPreset)

	mux.HandleFunc("GET /api/skills", s.listarSkills)
	mux.HandleFunc("PATCH /api/skills/{nome}", s.ativarSkill)

	mux.HandleFunc("GET /api/mcp", s.listarMCP)
	mux.HandleFunc("POST /api/mcp", s.salvarMCP)
	mux.HandleFunc("DELETE /api/mcp/{nome}", s.apagarMCP)
	mux.HandleFunc("POST /api/mcp/testar", s.testarMCP)

	mux.HandleFunc("GET /api/sugestoes", s.sugestoes)
	mux.HandleFunc("GET /api/providers", s.providers)
	mux.HandleFunc("GET /api/local/estado", s.estadoLocal)
	mux.HandleFunc("POST /api/local/baixar", s.baixarModelo)
	mux.HandleFunc("POST /api/upload", s.upload)
	mux.HandleFunc("POST /api/transcrever", s.transcrever)

	if s.op.DirUI != "" {
		mux.Handle("/", s.arquivosUI())
	}

	var h http.Handler = mux
	h = s.autenticacao(h)
	h = s.limitaTaxa(h)
	h = s.cors(h)
	h = s.validaHost(h)
	h = cabecalhosSeguranca(h)
	h = recuperaPanico(h)
	return h
}

func (s *Servidor) httpServer() *http.Server {
	return &http.Server{
		Handler:           s.Rotas(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // uploads grandes
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
		// WriteTimeout fica 0: respostas em streaming podem levar minutos.
	}
}

// Inicia sobe o servidor HTTP com timeouts seguros.
func (s *Servidor) Inicia(endereco string) error {
	l, err := net.Listen("tcp", endereco)
	if err != nil {
		return err
	}
	return s.Serve(l)
}

// Serve atende num listener já aberto (o app desktop usa uma porta livre aleatória).
func (s *Servidor) Serve(l net.Listener) error {
	go s.RecarregaMCP(context.Background())
	return s.httpServer().Serve(l)
}

// EnderecoPadrao devolve host:porta respeitando CUTIAZINHA_HOST (padrão 127.0.0.1).
func EnderecoPadrao(portaPadrao string) string {
	host := os.Getenv("CUTIAZINHA_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	porta := os.Getenv("CUTIAZINHA_PORT")
	if porta == "" {
		porta = portaPadrao
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		log.Printf("⚠️  ATENÇÃO: o core vai escutar em %q (fora do loopback). Outros aparelhos da rede poderão acessar — o token continua obrigatório.", host) // #nosec G706 -- variável de ambiente local, entre aspas
	}
	return net.JoinHostPort(host, porta)
}

func (s *Servidor) health(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- utilidades -------------------------------------------------------------

func responderJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// msgSemProvedor é mostrada à pessoa usuária, por isso começa com maiúscula.
const msgSemProvedor = "Nenhum provedor de IA está configurado. Abra as Configurações para escolher um."

var errSemProvedor = fmt.Errorf("%s", msgSemProvedor)

func responderErro(w http.ResponseWriter, status int, err error) {
	msg := err.Error()
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		status = http.StatusRequestEntityTooLarge
		msg = "o conteúdo enviado passou do limite de " + tamanhoLegivel(maxErr.Limit) + "; envie algo menor"
	}
	if errors.Is(err, brain.ErrNaoEncontrado) {
		status = http.StatusNotFound
	}
	responderJSON(w, status, map[string]string{"erro": seguranca.Redige(msg)})
}

// lerJSON decodifica o corpo com limite de tamanho e sem campos extras perigosos.
func lerJSON(w http.ResponseWriter, r *http.Request, limite int64, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, limite)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(destino); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return err
		}
		return fmt.Errorf("os dados enviados vieram num formato inesperado (atualize a página e tente de novo): %w", err)
	}
	return nil
}

func jsonTexto(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

// tamanhoLegivel escreve bytes como "4 KB" ou "25 MB".
func tamanhoLegivel(n int64) string {
	if n >= 1<<20 {
		return fmt.Sprintf("%d MB", n>>20)
	}
	return fmt.Sprintf("%d KB", (n+1023)>>10)
}
