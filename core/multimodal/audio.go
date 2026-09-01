package multimodal

import (
	"fmt"
	"io"
	"strings"
)

// ProcessaAudio valida o formato e copia o áudio do origem para o destino
// em buffers dimensionados, sem carregar o arquivo inteiro na RAM.
func ProcessaAudio(origem io.Reader, destino io.Writer, nome string) (string, error) {
	formato := detectaFormatoAudio(nome)
	if formato == "" {
		return "", fmt.Errorf("formato de áudio não suportado: %s", nome)
	}

	buf := make([]byte, 4096)
	if _, err := io.CopyBuffer(destino, origem, buf); err != nil {
		return "", fmt.Errorf("falha ao processar áudio: %w", err)
	}
	return formato, nil
}

func detectaFormatoAudio(nome string) string {
	ext := strings.ToLower(nome)
	switch {
	case strings.HasSuffix(ext, ".wav"):
		return "audio/wav"
	case strings.HasSuffix(ext, ".mp3"):
		return "audio/mpeg"
	case strings.HasSuffix(ext, ".ogg"):
		return "audio/ogg"
	case strings.HasSuffix(ext, ".opus"):
		return "audio/opus"
	case strings.HasSuffix(ext, ".m4a"), strings.HasSuffix(ext, ".aac"):
		return "audio/aac"
	case strings.HasSuffix(ext, ".webm"):
		return "audio/webm"
	default:
		return ""
	}
}
