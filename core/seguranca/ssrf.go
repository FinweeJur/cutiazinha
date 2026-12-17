package seguranca

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

// ErrDestinoBloqueado indica tentativa de acessar a rede interna (SSRF).
var ErrDestinoBloqueado = errors.New("destino bloqueado: endereço interno ou privado")

var faixasBloqueadas = func() []netip.Prefix {
	var out []netip.Prefix
	for _, s := range []string{
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8",
		"169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.168.0.0/16",
		"198.18.0.0/15", "224.0.0.0/4", "240.0.0.0/4",
		"::/128", "::1/128", "fc00::/7", "fe80::/10", "ff00::/8", "64:ff9b::/96",
		"::/96",          // IPv4-compatível (obsoleto): ::a.b.c.d
		"64:ff9b:1::/48", // NAT64 local
		"2001::/32",      // Teredo
		"2001:db8::/32",  // documentação
		"100::/64",       // descarte
		"2002::/16",      // 6to4 (embute um IPv4)
	} {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}()

// IPBloqueado diz se o IP pertence à rede local, loopback ou faixas reservadas.
func IPBloqueado(ip netip.Addr) bool {
	ip = ip.Unmap()
	for _, p := range faixasBloqueadas {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// ClienteSeguro devolve um http.Client que recusa conexões a IPs internos
// (checado DEPOIS da resolução DNS, então DNS rebinding não passa) e
// limita redirecionamentos e tempo total.
//
// Use para qualquer URL que venha do modelo de IA (ex.: ler_pagina).
func ClienteSeguro(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil {
				return ErrDestinoBloqueado
			}
			if IPBloqueado(ip) {
				return fmt.Errorf("%w (%s)", ErrDestinoBloqueado, ip)
			}
			return nil
		},
	}
	transporte := &http.Transport{
		// Sem proxy: com proxy, a checagem de IP veria só o IP do proxy.
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transporte,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("redirecionamentos demais")
			}
			return ValidaURLPublica(req.URL)
		},
	}
}

// ValidaURLPublica faz a checagem barata (antes de conectar): só http/https,
// sem credenciais na URL e sem IP literal interno.
func ValidaURLPublica(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("esquema não permitido: %q", u.Scheme)
	}
	if u.User != nil {
		return errors.New("URL com usuário/senha não é permitida")
	}
	host := u.Hostname()
	if host == "" {
		return errors.New("URL sem host")
	}
	if host == "localhost" || len(host) > 10 && host[len(host)-10:] == ".localhost" {
		return ErrDestinoBloqueado
	}
	if ip, err := netip.ParseAddr(host); err == nil && IPBloqueado(ip) {
		return ErrDestinoBloqueado
	}
	return nil
}

// ResolveEValida é útil em testes e checagens prévias: resolve o host e
// recusa se algum IP for interno.
func ResolveEValida(ctx context.Context, host string) error {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		if IPBloqueado(ip) {
			return ErrDestinoBloqueado
		}
	}
	return nil
}
