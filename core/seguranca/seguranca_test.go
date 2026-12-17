package seguranca

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func cifraTeste(t *testing.T, b byte) *Cifra {
	t.Helper()
	c, err := NovaCifra(bytes.Repeat([]byte{b}, TamanhoChave))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCifraIdaEVolta(t *testing.T) {
	c := cifraTeste(t, 1)
	for _, texto := range []string{"sk-123", "açaí com tapioca 🦝", strings.Repeat("x", 100000)} {
		cif, err := c.Cifrar(texto)
		if err != nil {
			t.Fatal(err)
		}
		if !EstaCifrado(cif) || strings.Contains(cif, texto) {
			t.Fatalf("não cifrou: %q", cif[:20])
		}
		claro, err := c.Decifrar(cif)
		if err != nil || claro != texto {
			t.Fatalf("ida e volta falhou: %v", err)
		}
	}
	if v, _ := c.Cifrar(""); v != "" {
		t.Fatal("vazio deve continuar vazio")
	}
}

func TestNonceUnico(t *testing.T) {
	c := cifraTeste(t, 2)
	a, _ := c.Cifrar("mesmo texto")
	b, _ := c.Cifrar("mesmo texto")
	if a == b {
		t.Fatal("dois cifrados iguais: nonce repetido")
	}
}

func TestAdulteracaoEChaveErrada(t *testing.T) {
	c := cifraTeste(t, 3)
	cif, _ := c.Cifrar("segredo")
	adulterado := cif[:len(cif)-2] + "AA"
	if _, err := c.Decifrar(adulterado); !errors.Is(err, ErrDecifrar) {
		t.Fatalf("adulteração não detectada: %v", err)
	}
	outra := cifraTeste(t, 4)
	if _, err := outra.Decifrar(cif); !errors.Is(err, ErrDecifrar) {
		t.Fatalf("chave errada não detectada: %v", err)
	}
	if _, err := c.Decifrar("v1:%%%"); err == nil {
		t.Fatal("base64 inválido deveria falhar")
	}
}

func TestTextoPuroLegado(t *testing.T) {
	c := cifraTeste(t, 5)
	if v, err := c.Decifrar("sk-antigo"); err != nil || v != "sk-antigo" {
		t.Fatal("texto puro antigo deve passar direto")
	}
}

func TestChaveCurta(t *testing.T) {
	if _, err := NovaCifra([]byte("curta")); err == nil {
		t.Fatal("chave curta deveria falhar")
	}
}

func TestCifrarComSenha(t *testing.T) {
	cif, err := CifrarComSenha([]byte("backup"), "senha boa")
	if err != nil {
		t.Fatal(err)
	}
	if v, err := DecifrarComSenha(cif, "senha boa"); err != nil || string(v) != "backup" {
		t.Fatalf("decifrar com senha: %v", err)
	}
	if _, err := DecifrarComSenha(cif, "senha ruim"); err == nil {
		t.Fatal("senha errada deveria falhar")
	}
	if _, err := CifrarComSenha([]byte("x"), ""); err == nil {
		t.Fatal("senha vazia deveria falhar")
	}
}

func TestChaveMestraArquivo(t *testing.T) {
	t.Setenv("CUTIAZINHA_SENHA", "")
	dir := t.TempDir()
	k1, err := CarregaOuCriaChave(dir)
	if err != nil || len(k1) != TamanhoChave {
		t.Fatalf("criar chave: %v", err)
	}
	info, _ := os.Stat(filepath.Join(dir, "chave.mestra"))
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissão da chave = %v, esperado 0600", info.Mode().Perm())
	}
	k2, _ := CarregaOuCriaChave(dir)
	if !bytes.Equal(k1, k2) {
		t.Fatal("a chave mudou entre execuções")
	}
	os.WriteFile(filepath.Join(dir, "chave.mestra"), []byte("lixo"), 0o600)
	if _, err := CarregaOuCriaChave(dir); err == nil {
		t.Fatal("arquivo corrompido deveria falhar")
	}
}

func TestChaveDeSenha(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CUTIAZINHA_SENHA", "minha senha longa")
	k1, err := CarregaOuCriaChave(dir)
	if err != nil {
		t.Fatal(err)
	}
	k2, _ := CarregaOuCriaChave(dir)
	if !bytes.Equal(k1, k2) {
		t.Fatal("mesma senha + mesmo sal deveriam dar a mesma chave")
	}
	t.Setenv("CUTIAZINHA_SENHA", "outra")
	k3, _ := CarregaOuCriaChave(dir)
	if bytes.Equal(k1, k3) {
		t.Fatal("senhas diferentes deram a mesma chave")
	}
}

func TestTokens(t *testing.T) {
	a, _ := GeraToken()
	b, _ := GeraToken()
	if len(a) != 64 || a == b {
		t.Fatal("tokens devem ter 64 hex e ser únicos")
	}
	if !TokensIguais(a, a) || TokensIguais(a, b) || TokensIguais("", "") {
		t.Fatal("comparação de tokens errada")
	}
}

func TestSegredosEMascara(t *testing.T) {
	for _, k := range []string{"deepseek_api_key", "github_token", "mcp_servidores", "x_senha"} {
		if !ChaveSecreta(k) {
			t.Errorf("%s deveria ser secreta", k)
		}
	}
	if ChaveSecreta("idioma") {
		t.Error("idioma não é segredo")
	}
	if Mascara("sk-1234567890") != "••••7890" || Mascara("curta") != "••••" || Mascara("") != "" {
		t.Error("máscara errada")
	}
	if !EMascara(Mascara("sk-1234567890")) {
		t.Error("EMascara deveria reconhecer")
	}
}

func TestRedige(t *testing.T) {
	txt := "erro: Authorization: Bearer abc.def-ghijkl e chave sk-abcdefghijk e meu-segredo-xyz"
	out := Redige(txt, "meu-segredo-xyz")
	for _, vaz := range []string{"abc.def-ghijkl", "sk-abcdefghijk", "meu-segredo-xyz"} {
		if strings.Contains(out, vaz) {
			t.Errorf("vazou %q em %q", vaz, out)
		}
	}
}

func TestIPBloqueado(t *testing.T) {
	bloq := []string{"127.0.0.1", "10.1.2.3", "192.168.0.10", "172.20.0.1", "169.254.169.254", "::1", "fd00::1", "100.64.1.1", "0.0.0.0", "::ffff:127.0.0.1"}
	for _, s := range bloq {
		if !IPBloqueado(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria estar bloqueado", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "200.160.2.3", "2001:4860:4860::8888"} {
		if IPBloqueado(netip.MustParseAddr(s)) {
			t.Errorf("%s não deveria estar bloqueado", s)
		}
	}
}

func TestValidaURLPublica(t *testing.T) {
	ruins := []string{"file:///etc/passwd", "gopher://x", "http://localhost/", "http://127.0.0.1:11434", "http://user:pw@exemplo.org", "http://[::1]/", "http://169.254.169.254/latest/meta-data", "http://app.localhost/"}
	for _, s := range ruins {
		u, _ := url.Parse(s)
		if err := ValidaURLPublica(u); err == nil {
			t.Errorf("%s deveria ser recusada", s)
		}
	}
	u, _ := url.Parse("https://www.gov.br/")
	if err := ValidaURLPublica(u); err != nil {
		t.Errorf("gov.br deveria passar: %v", err)
	}
}

func TestClienteSeguroBloqueiaLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("interno")) }))
	defer srv.Close()
	c := ClienteSeguro(5 * time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	_, err := c.Do(req)
	if err == nil || !errors.Is(err, ErrDestinoBloqueado) {
		t.Fatalf("acesso ao loopback deveria ser bloqueado na conexão: %v", err)
	}
}

func FuzzDecifrar(f *testing.F) {
	c, _ := NovaCifra(bytes.Repeat([]byte{9}, TamanhoChave))
	ok, _ := c.Cifrar("semente")
	f.Add(ok)
	f.Add("v1:")
	f.Add("v1:AAAA")
	f.Add("texto qualquer")
	f.Fuzz(func(t *testing.T, s string) {
		_, _ = c.Decifrar(s) // nunca pode causar pânico
		_, _ = DecifrarComSenha(s, "x")
	})
}
