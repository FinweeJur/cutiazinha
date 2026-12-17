package seguranca

import (
	"net/netip"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCortaUTF8(t *testing.T) {
	s := strings.Repeat("a", 399) + "ção🦝"
	for n := 395; n < len(s)+2; n++ {
		c := CortaUTF8(s, n)
		if !utf8.ValidString(c) || len(c) > n {
			t.Fatalf("CortaUTF8(%d) = inválido ou grande demais (%d bytes)", n, len(c))
		}
	}
}

func TestIPv6EmbutidosBloqueados(t *testing.T) {
	for _, s := range []string{"::7f00:1", "::a00:1", "2002:7f00:1::1", "64:ff9b:1::a00:1", "2001::1", "2001:db8::1", "100::1"} {
		if !IPBloqueado(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria ser bloqueado", s)
		}
	}
	if IPBloqueado(netip.MustParseAddr("2606:4700:4700::1111")) {
		t.Error("IPv6 público não deveria ser bloqueado")
	}
}
