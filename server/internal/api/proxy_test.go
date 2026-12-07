package api

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"
)

func TestClientIPTrustedProxy(t *testing.T) {
	s := &Server{proxies: parseNets([]string{"192.168.1.2", "10.9.0.0/16"})}

	cases := []struct {
		name, remote, xff, want string
	}{
		{"direct client", "203.0.113.7:5000", "", "203.0.113.7"},
		{"untrusted peer cannot spoof", "203.0.113.7:5000", "192.168.1.50", "203.0.113.7"},
		{"via proxy from internet", "192.168.1.2:443", "203.0.113.7", "203.0.113.7"},
		{"via proxy from lan", "192.168.1.2:443", "192.168.1.50", "192.168.1.50"},
		{"spoofed first hop ignored", "192.168.1.2:443", "192.168.1.50, 203.0.113.7", "203.0.113.7"},
		{"chain of trusted proxies", "192.168.1.2:443", "203.0.113.7, 10.9.1.1", "203.0.113.7"},
	}

	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}

		if got := s.clientIP(r).String(); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.168.1.2:443"
	r.Header.Set("X-Forwarded-For", "garbage")

	if ip := s.clientIP(r); ip != nil || isPrivate(ip) {
		t.Errorf("unparsable X-Forwarded-For must not count as private, got %v", ip)
	}
}

func TestSecureBehindProxy(t *testing.T) {
	s := &Server{proxies: parseNets([]string{"192.168.1.2"})}

	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.168.1.2:443"
	r.Header.Set("X-Forwarded-Proto", "https")

	if !s.secure(r) {
		t.Error("X-Forwarded-Proto https from a trusted proxy should count as secure")
	}

	r.RemoteAddr = "192.168.1.60:443"
	if s.secure(r) {
		t.Error("X-Forwarded-Proto from an untrusted peer must be ignored")
	}

	r.TLS = &tls.ConnectionState{}
	if !s.secure(r) {
		t.Error("direct TLS is secure")
	}
}
