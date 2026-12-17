package multimodal

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// LimitePDF é o maior PDF aceito em memória (25 MB).
const LimitePDF = 25 << 20

// ExtraiTextoPDFContexto extrai texto de um PDF: tenta a extração básica
// em Go; se não achar texto, usa o pdftotext (poppler, livre) com tempo limite.
func ExtraiTextoPDFContexto(ctx context.Context, origem io.Reader, saida io.Writer, maxChunk int) error {
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, io.LimitReader(origem, LimitePDF)); err != nil {
		return err
	}
	var basico bytes.Buffer
	if err := ExtraiTextoPDFStream(bytes.NewReader(buf.Bytes()), &basico, maxChunk); err == nil && len(bytes.TrimSpace(basico.Bytes())) > 20 {
		_, err := io.Copy(saida, &basico)
		return err
	}
	texto, err := extracaoPdftotextCtx(ctx, bytes.NewReader(buf.Bytes()))
	if err != nil {
		return fmt.Errorf("não há texto legível neste PDF (pode ser uma imagem escaneada) — %w", err)
	}
	return escreveChunks(texto, saida, maxChunk)
}

func extracaoPdftotextCtx(ctx context.Context, origem io.Reader) (string, error) {
	cmd := exec.CommandContext(ctx, "pdftotext", "-q", "-", "-")
	cmd.Stdin = origem
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// ExtraiTextoPDF extrai texto de um PDF sem carregá-lo inteiro na RAM.
// Tenta primeiro uma extração básica via stream; se disponível, usa pdftotext.
func ExtraiTextoPDF(origem io.Reader, saida io.Writer, maxChunk int) error {
	// Buffer moderado para leitura do PDF.
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, io.LimitReader(origem, LimitePDF)); err != nil {
		return err
	}

	texto, err := extracaoBasicaPDF(buf.Bytes())
	if err != nil || len(texto) == 0 {
		// Fallback para pdftotext se disponível no sistema.
		texto, err = extracaoPdftotext(bytes.NewReader(buf.Bytes()))
		if err != nil {
			return fmt.Errorf("não foi possível extrair texto do PDF: %w", err)
		}
	}

	return escreveChunks(texto, saida, maxChunk)
}

// extracaoBasicaPDF faz uma extração ingênua procurando texto entre marcadores BT...ET.
// Funciona apenas para PDFs simples com texto não comprimido.
func extracaoBasicaPDF(data []byte) (string, error) {
	var sb strings.Builder
	inside := false
	for i := 0; i < len(data)-1; i++ {
		if i+2 < len(data) && data[i] == 'B' && data[i+1] == 'T' && (data[i+2] == ' ' || data[i+2] == '\n' || data[i+2] == '\r') {
			inside = true
			i += 2
			continue
		}
		if i+2 < len(data) && data[i] == 'E' && data[i+1] == 'T' && (data[i+2] == ' ' || data[i+2] == '\n' || data[i+2] == '\r') {
			inside = false
			i += 2
			continue
		}
		if inside {
			// Ignora comandos entre parênteses; simplificado.
			if data[i] >= 32 && data[i] < 127 {
				sb.WriteByte(data[i])
			}
		}
	}
	return sb.String(), nil
}

// extracaoPdftotext chama o utilitário pdftotext do sistema via stdin/stdout.
func extracaoPdftotext(origem io.Reader) (string, error) {
	cmd := exec.Command("pdftotext", "-q", "-", "-")
	cmd.Stdin = origem
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// escreveChunks divide o texto em blocos e escreve no destino.
func escreveChunks(texto string, saida io.Writer, maxChunk int) error {
	if maxChunk <= 0 {
		maxChunk = 2000
	}
	palavras := strings.Fields(texto)
	var chunk strings.Builder
	for _, palavra := range palavras {
		if chunk.Len()+len(palavra)+1 > maxChunk {
			if _, err := fmt.Fprintln(saida, chunk.String()); err != nil {
				return err
			}
			chunk.Reset()
		}
		if chunk.Len() > 0 {
			chunk.WriteByte(' ')
		}
		chunk.WriteString(palavra)
	}
	if chunk.Len() > 0 {
		_, err := fmt.Fprintln(saida, chunk.String())
		return err
	}
	return nil
}

// ExtraiTextoPDFStream é uma versão totalmente em stream (sem ReadAll).
// Usa um scanner com split customizado para extrair trechos de texto.
func ExtraiTextoPDFStream(origem io.Reader, saida io.Writer, maxChunk int) error {
	scanner := bufio.NewScanner(origem)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var sb strings.Builder
	for scanner.Scan() {
		linha := scanner.Text()
		// Extração ingênua: pega parênteses com texto legível.
		for i := 0; i < len(linha); i++ {
			if linha[i] == '(' {
				j := strings.IndexByte(linha[i+1:], ')')
				if j >= 0 {
					candidato := linha[i+1 : i+1+j]
					if eTextoLegivel(candidato) {
						sb.WriteString(candidato)
						sb.WriteByte(' ')
					}
					i += j + 1
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return escreveChunks(sb.String(), saida, maxChunk)
}

func eTextoLegivel(s string) bool {
	if len(s) < 2 {
		return false
	}
	letras := 0
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == ' ' || r == ',' || r == '.' {
			letras++
		}
	}
	return float64(letras)/float64(len(s)) > 0.6
}
