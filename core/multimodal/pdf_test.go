package multimodal

import (
	"bytes"
	"strings"
	"testing"
)

func TestExtraiTextoPDFStreamBasico(t *testing.T) {
	// PDF mínimo não comprimido com texto simples.
	pdf := `%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 44 >>
stream
BT
/F1 12 Tf
100 700 Td
(Olá mundo PDF) Tj
ET
endstream
endobj
xref
0 5
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
0000000214 00000 n 
trailer
<< /Size 5 /Root 1 0 R >>
startxref
313
%%EOF`

	var saida bytes.Buffer
	err := ExtraiTextoPDFStream(strings.NewReader(pdf), &saida, 2000)
	if err != nil {
		t.Fatalf("erro na extração: %v", err)
	}
	texto := saida.String()
	if !strings.Contains(texto, "Olá") && !strings.Contains(texto, "mundo") {
		t.Errorf("texto não extraído corretamente: %s", texto)
	}
}
