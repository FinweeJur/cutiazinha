package interfaces

import (
	"context"
	"encoding/json"
	"io"
)

// Mensagem representa uma mensagem no formato unificado OpenAI.
type Mensagem struct {
	Papel    string  `json:"role"`
	Conteudo string  `json:"content"`
	Anexos   []Anexo `json:"attachments,omitempty"`
	// ChamadasFerramenta: pedidos de ferramenta feitos pela IA (papel "assistant").
	ChamadasFerramenta []ChamadaFerramenta `json:"tool_calls,omitempty"`
	// IDChamada liga a resposta de uma ferramenta (papel "tool") ao pedido.
	IDChamada string `json:"tool_call_id,omitempty"`
}

// Anexo representa um arquivo anexado (imagem, PDF, áudio).
type Anexo struct {
	Tipo       string `json:"type"`
	Nome       string `json:"name"`
	Tamanho    int64  `json:"size"`
	StreamBase string `json:"data,omitempty"` // base64 ou URL
}

// DefFerramenta descreve uma ferramenta oferecida ao modelo (function calling).
type DefFerramenta struct {
	Nome       string          `json:"name"`
	Descricao  string          `json:"description"`
	Parametros json.RawMessage `json:"parameters"` // JSON Schema
}

// ChamadaFerramenta é um pedido do modelo para executar uma ferramenta.
type ChamadaFerramenta struct {
	ID         string `json:"id"`
	Nome       string `json:"name"`
	Argumentos string `json:"arguments"` // JSON em texto
}

// RequisicaoChat agrupa os dados para uma requisição de chat.
type RequisicaoChat struct {
	ConversaID  string     `json:"conversa_id,omitempty"`
	Modelo      string     `json:"modelo,omitempty"`
	Provedor    string     `json:"provedor,omitempty"` // força um provedor (ex.: "Ollama")
	PresetID    string     `json:"preset_id,omitempty"`
	Mensagens   []Mensagem `json:"mensagens"`
	Temperatura float64    `json:"temperatura,omitempty"`
	// Ferramentas não vem da UI: é preenchido pelo agente.
	Ferramentas []DefFerramenta `json:"-"`
}

// Uso conta tokens de uma resposta (equivalente ao /context do PicoClaw).
type Uso struct {
	Entrada int `json:"entrada"`
	Saida   int `json:"saida"`
}

// TipoEvento classifica os eventos do stream.
type TipoEvento string

const (
	EventoDelta    TipoEvento = "delta"    // pedaço de texto
	EventoFim      TipoEvento = "fim"      // resposta terminou
	EventoUso      TipoEvento = "uso"      // contagem de tokens
	EventoChamadas TipoEvento = "chamadas" // o modelo pediu ferramentas
	EventoProvedor TipoEvento = "provedor" // qual provedor está respondendo
	EventoAviso    TipoEvento = "aviso"    // ex.: fallback para outro provedor
)

// Evento é um item do stream de resposta.
type Evento struct {
	Tipo     TipoEvento
	Texto    string
	Uso      *Uso
	Chamadas []ChamadaFerramenta
}

// RespostaStreaming é o callback chamado para cada evento do LLM.
type RespostaStreaming func(Evento) error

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
	PegaConversa(id string) (Conversa, error)
	RenomeiaConversa(id, titulo string) error
	ApagaConversa(id string) error
	SalvaMensagem(conversaID string, m MensagemSalva) (int64, error)
	ListaMensagens(conversaID string) ([]MensagemSalva, error)
}

// Conversa representa uma conversa salva.
type Conversa struct {
	ID           string `json:"id"`
	Titulo       string `json:"titulo"`
	CriadaEm     int64  `json:"criadaEm"`
	AtualizadaEm int64  `json:"atualizadaEm"`
}

// MensagemSalva é uma mensagem do histórico persistido.
type MensagemSalva struct {
	ID            int64  `json:"id"`
	Papel         string `json:"papel"`
	Conteudo      string `json:"conteudo"`
	Provedor      string `json:"provedor,omitempty"`
	TokensEntrada int    `json:"tokensEntrada,omitempty"`
	TokensSaida   int    `json:"tokensSaida,omitempty"`
	EnviadaEm     int64  `json:"enviadaEm"`
}

// IAudio agrupa operações de áudio.
type IAudio interface {
	Gravar(ctx context.Context, destino io.Writer) error
	Reproduzir(origem io.Reader) error
}

// ISTT define transcrição de fala para texto.
type ISTT interface {
	Transcrever(ctx context.Context, origem io.Reader, nomeArquivo, idioma string) (string, error)
}

// ITTS define texto para fala.
type ITTS interface {
	Falar(ctx context.Context, texto string, destino io.Writer) error
}
