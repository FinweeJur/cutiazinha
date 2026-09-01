package multimodal

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestProcessaImagemRedimensiona(t *testing.T) {
	// Cria uma imagem 2000x1000.
	img := image.NewRGBA(image.Rect(0, 0, 2000, 1000))
	var origem bytes.Buffer
	_ = png.Encode(&origem, img)

	var destino bytes.Buffer
	contentType, err := ProcessaImagem(&origem, &destino, 1024)
	if err != nil {
		t.Fatalf("falha ao processar imagem: %v", err)
	}
	if contentType != "image/jpeg" && contentType != "image/png" {
		t.Errorf("contentType inesperado: %s", contentType)
	}

	// Decodifica e verifica dimensões.
	out, _, err := image.Decode(&destino)
	if err != nil {
		t.Fatalf("falha ao decodificar imagem processada: %v", err)
	}
	bounds := out.Bounds()
	if bounds.Dx() > 1024 || bounds.Dy() > 1024 {
		t.Errorf("imagem não foi redimensionada corretamente: %dx%d", bounds.Dx(), bounds.Dy())
	}
}
