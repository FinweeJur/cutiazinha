package multimodal

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	_ "image/gif"
)

// ProcessaImagem lê uma imagem, redimensiona para no máximo maxLado pixels no maior lado
// e escreve no destino em formato JPEG. Nunca carrega o arquivo inteiro em memória fora
// do decode necessário da imagem.
func ProcessaImagem(origem io.Reader, destino io.Writer, maxLado int) (string, error) {
	if maxLado <= 0 {
		maxLado = 1024
	}

	img, formato, err := image.Decode(origem)
	if err != nil {
		return "", fmt.Errorf("falha ao decodificar imagem: %w", err)
	}

	img = redimensionar(img, maxLado)

	var contentType string
	switch formato {
	case "png":
		contentType = "image/png"
		if err := png.Encode(destino, img); err != nil {
			return "", err
		}
	default:
		contentType = "image/jpeg"
		if err := jpeg.Encode(destino, img, &jpeg.Options{Quality: 85}); err != nil {
			return "", err
		}
	}
	return contentType, nil
}

// redimensionar mantém a proporção e limita o maior lado a maxLado.
func redimensionar(img image.Image, maxLado int) image.Image {
	bounds := img.Bounds()
	largura := bounds.Dx()
	altura := bounds.Dy()

	if largura <= maxLado && altura <= maxLado {
		return img
	}

	fator := float64(maxLado) / float64(max(largura, altura))
	novaLargura := int(float64(largura) * fator)
	novaAltura := int(float64(altura) * fator)

	return resizeNearest(img, novaLargura, novaAltura)
}

// resizeNearest implementa redimensionamento simples por vizinho mais próximo.
// Para produção pode ser substituído por interpolação bilinear da stdlib (draw.CatmullRom).
func resizeNearest(src image.Image, w, h int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	bounds := src.Bounds()
	sx := float64(bounds.Dx()) / float64(w)
	sy := float64(bounds.Dy()) / float64(h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx0 := int(float64(x) * sx)
			sy0 := int(float64(y) * sy)
			dst.Set(x, y, src.At(bounds.Min.X+sx0, bounds.Min.Y+sy0))
		}
	}
	return dst
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// CodificaBase64Stream lê um reader em buffers e escreve a saída base64.
// Usada para converter imagens/PDFs/áudios para envio em APIs multimodais.
func CodificaBase64Stream(origem io.Reader, destino io.Writer) error {
	writer := base64.NewEncoder(base64.StdEncoding, destino)
	defer writer.Close()
	buf := make([]byte, 4096)
	_, err := io.CopyBuffer(writer, origem, buf)
	return err
}

// DecodificaBase64Stream decodifica base64 de um reader para um writer em buffers.
func DecodificaBase64Stream(origem io.Reader, destino io.Writer) error {
	reader := base64.NewDecoder(base64.StdEncoding, bufio.NewReader(origem))
	buf := make([]byte, 4096)
	_, err := io.CopyBuffer(destino, reader, buf)
	return err
}
