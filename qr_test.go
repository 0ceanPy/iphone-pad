package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPairingMethodsInvalidateEachOther(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	for _, first := range []string{"12345678", "qr-secret"} {
		s := server{host: "192.168.1.2:8443", network: network, code: "12345678", qr: "qr-secret"}
		local, err := s.qrHandler("127.0.0.1:1234", "/private")
		if err != nil {
			t.Fatal(err)
		}
		display := func(url string) string {
			w := httptest.NewRecorder()
			local.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
			return w.Body.String()
		}
		const url = "http://127.0.0.1:1234/private"
		if !strings.Contains(display(url), "data:image/png") || strings.Contains(display("http://example.org/private"), "<img") || strings.Contains(display(url+"x"), "<img") {
			t.Fatal("wrong QR visibility")
		}
		for i, body := range []string{first, "12345678", "qr-secret", ""} {
			r := httptest.NewRequest("POST", "/pair", strings.NewReader(body))
			r.Host = s.host
			r.RemoteAddr = "192.168.1.3:1234"
			r.Header.Set("Origin", "https://"+s.host)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			if i == 0 && w.Code != 200 || i > 0 && w.Code != 401 {
				t.Fatalf("attempt %d: %d", i, w.Code)
			}
		}
		if s.qr != "" || s.code != "" || s.token == "" || strings.Contains(display(url), "<img") {
			t.Fatal("credentials still exposed")
		}
	}
}

func TestDirectPairing(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	s := server{direct: true, host: "192.168.1.2:8080", network: network, code: "12345678", qr: "qr-secret", apply: func(event) error { return nil }}
	if s.pairingURL() != "http://192.168.1.2:8080/#pair=qr-secret" {
		t.Fatal(s.pairingURL())
	}
	post := func(path, origin, client, body string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Host = s.host
		r.RemoteAddr = client + ":1234"
		r.Header.Set("Origin", origin)
		r.Header.Set("Authorization", "Bearer "+s.token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %d want %d", path, w.Code, want)
		}
	}
	post("/pair", "https://"+s.host, "192.168.1.3", "qr-secret", 403)
	post("/pair", s.origin(), "192.168.1.3", "qr-secret", 200)
	post("/pair", s.origin(), "192.168.1.3", "qr-secret", 401)
	post("/event", s.origin(), "192.168.1.4", `{"key":"click"}`, 403)
	post("/event", s.origin(), "192.168.1.3", `{"key":"click"}`, 204)
}
