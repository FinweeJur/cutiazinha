// Package whispercpp transcreve áudio com o servidor do whisper.cpp
// (MIT, roda 100% local). Inicie com, por exemplo:
//
//	whisper-server -m models/ggml-base.bin --port 8082 --convert
//
// (--convert usa o ffmpeg para aceitar webm/ogg vindos do navegador).
package whispercpp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// Cliente fala com o endpoint /inference do whisper-server.
type Cliente struct {
	BaseURL string
	HTTP    *http.Client
}

// Novo cria o cliente.
func Novo(baseURL string) *Cliente {
	return &Cliente{
		BaseURL: strings.TrimSuffix(baseURL, "/"),
		HTTP:    &http.Client{Timeout: 5 * time.Minute},
	}
}

// Transcrever envia o áudio e devolve o texto.
func (c *Cliente) Transcrever(ctx context.Context, origem io.Reader, nomeArquivo, idioma string) (string, error) {
	if idioma == "" || strings.HasPrefix(idioma, "pt") {
		idioma = "pt"
	} else if strings.HasPrefix(idioma, "es") {
		idioma = "es"
	}
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	fw, err := mw.CreateFormFile("file", nomeArquivo)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(fw, io.LimitReader(origem, 25<<20)); err != nil {
		return "", err
	}
	_ = mw.WriteField("response_format", "json")
	_ = mw.WriteField("language", idioma)
	_ = mw.WriteField("temperature", "0")
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/inference", &corpo)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("não consegui falar com o whisper.cpp: %w", err)
	}
	defer resp.Body.Close()
	bruto, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("whisper.cpp respondeu %d: %s", resp.StatusCode, strings.TrimSpace(string(bruto)))
	}
	var r struct {
		Text  string `json:"text"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(bruto, &r); err != nil {
		return "", err
	}
	if r.Error != "" {
		return "", fmt.Errorf("whisper.cpp: %s", r.Error)
	}
	return strings.TrimSpace(r.Text), nil
}
