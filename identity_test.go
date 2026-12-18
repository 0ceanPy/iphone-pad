package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRememberRestartRevoke(t *testing.T) {
	for _, direct := range []bool{true, false} {
		_, netmask, _ := net.ParseCIDR("192.168.3.0/24")
		path := filepath.Join(t.TempDir(), "device.pub")
		fresh := func() *server {
			return &server{network: netmask, direct: direct, host: "192.168.3.2:8443", deviceFile: path, code: "12345678", qr: "pair", apply: func(event) error { return nil }}
		}
		s := fresh()
		pub, key, _ := ed25519.GenerateKey(rand.Reader)
		remote := "192.168.3.10:4321"
		post := func(route, body, challenge string, want int) string {
			t.Helper()
			r := httptest.NewRequest("POST", route, strings.NewReader(body))
			r.Host = s.host
			r.RemoteAddr = remote
			r.Header.Set("Origin", s.origin())
			r.Header.Set("X-Pad-Device", base64.StdEncoding.EncodeToString(pub))
			r.Header.Set("X-Pad-Challenge", challenge)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			if w.Code != want {
				t.Fatalf("%s %d expected %d", route, w.Code, want)
			}
			return w.Body.String()
		}
		old := post("/pair", "pair", "", 200)
		s = fresh()
		if err := s.loadDevice(); err != nil || !bytes.Equal(s.device, pub) {
			t.Fatal(err)
		}
		post("/pair", "pair", "", 401)
		prove := func(id string) string { return base64.StdEncoding.EncodeToString(ed25519.Sign(key, []byte(id))) }
		id := post("/challenge", "", "", 200)
		post("/resume", "bad", id, 401)
		id = post("/challenge", "", "", 200)
		s.challenges[id] = time.Now().Add(-time.Minute)
		post("/resume", prove(id), id, 401)
		id = post("/challenge", "", "", 200)
		remote = "192.168.3.11:4321"
		post("/resume", prove(id), id, 401)
		id = post("/challenge", "", "", 200)
		token := post("/resume", prove(id), id, 200)
		if token == old || token == "" {
			t.Fatal("session did not rotate")
		}
		post("/resume", prove(id), id, 401)
		if err := s.forget(); err != nil || s.token != "" || s.qr == "" {
			t.Fatal(err)
		}
		post("/challenge", "", "", 401)
		s = fresh()
		if err := s.loadDevice(); err != nil || len(s.device) != 0 {
			t.Fatal(err)
		}
	}
}
func TestCertReuse(t *testing.T) {
	dir := t.TempDir()
	ip := net.ParseIP("192.168.0.10")
	first, err := loadCertificate(dir, ip)
	if err != nil {
		t.Fatal(err)
	}
	next, err := loadCertificate(dir, ip)
	if err != nil || !bytes.Equal(first.Certificate[0], next.Certificate[0]) {
		t.Fatal("certificate not reused", err)
	}
}
