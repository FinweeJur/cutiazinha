package interfaces

import (
	"context"
	"io"
)

// Mensagem representa uma mensagem no formato unificado OpenAI.
type Mensagem struct {
	Papel     string  `json:"role"`
	Conteudo  string  `json:"content"`
	Anexos    []Anexo `json:"attachments,omitempty"`
}

// Anexo representa um arquivo anexado (imagem, PDF, áudio).
type Anexo struct {
	Tipo       string `json:"type"`
	Nome       string `json:"name"`
	Tamanho    int64  `json:"size"`
	StreamBase string `json:"data,omitempty"` // base64 ou URL
}

// RequisicaoChat agrupa os dados para uma requisição de chat.
type RequisicaoChat struct {
	Modelo      string
	Mensagens   []Mensagem
	Temperatura float64
}

// RespostaStreaming é o callback para cada fragmento de resposta do LLM.
type RespostaStreaming func(delta string, done bool) error

// ILLM define o contrato para provedores de linguagem.
type ILLM interface {
	Nome() string
	CompletaStream(ctx context.Context, req RequisicaoChat, callback RespostaStreaming) error
}

// IStorage define o contrato para persistência local.
type IStorage interface {
	Inicializa() error
	DefineConfig(chave, valor string) error
	PegaConfig(chave string) (string, error)
	ListaConfigs() (map[string]string, error)
	SalvaConversa(conv Conversa) error
	ListaConversas() ([]Conversa, error)
}

// Conversa representa uma conversa salva.
type Conversa struct {
	ID        string
	Titulo    string
	CriadaEm  int64
	AtualizadaEm int64
}

// IAudio agrupa operações de áudio.
type IAudio interface {
	Gravar(ctx context.Context, destino io.Writer) error
	Reproduzir(origem io.Reader) error
}

// ISTT define transcrição de fala para texto.
type ISTT interface {
	Transcrever(ctx context.Context, origem io.Reader) (string, error)
}

// ITTS define texto para fala.
type ITTS interface {
	Falar(ctx context.Context, texto string, destino io.Writer) error
}
