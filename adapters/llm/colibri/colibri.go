package colibri

import (
	"context"
	"fmt"

	"cutiazinha/core/interfaces"
)

// ClienteColibri implementa interfaces.ILLM para o engine Colibri.
// Primeira versão planejada via exec.Command("coli", "chat") ou bind cgo.
type ClienteColibri struct {
	caminhoBin string
	modelo     string
}

// Novo cria um adapter Colibri.
func Novo(caminhoBin, modelo string) interfaces.ILLM {
	if caminhoBin == "" {
		caminhoBin = "coli"
	}
	return &ClienteColibri{caminhoBin: caminhoBin, modelo: modelo}
}

// Nome retorna o nome do provedor.
func (c *ClienteColibri) Nome() string {
	return "Colibri"
}

// CompletaStream executa o binário Colibri e faz streaming da resposta.
func (c *ClienteColibri) CompletaStream(ctx context.Context, req interfaces.RequisicaoChat, cb interfaces.RespostaStreaming) error {
	_ = req
	_ = cb
	return fmt.Errorf("o adapter Colibri ainda não foi implementado")
}
