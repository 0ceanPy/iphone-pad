package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestPairAndInput(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	var got []event
	s := server{host: "192.168.1.2:8443", network: network, code: "01234567", apply: func(e event) error { got = append(got, e); return nil }}
	origin := "https://" + s.host
	remote := "192.168.1.3:1234"
	token := ""
	post := func(path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Host = s.host
		r.RemoteAddr = remote
		r.Header.Set("Origin", origin)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s: %d want %d", path, w.Code, status)
		}
		return w.Body.String()
	}
	post("/event", `{"key":"click"}`, 401)
	post("/pair", "bad", 401)
	token = post("/pair", "01234567", 200)
	post("/pair", "01234567", 401)
	post("/event", `{"key":"move","x":501}`, 400)
	post("/event", `{"key":"unknown"}`, 400)
	post("/event", strings.Repeat("a", 33000), 413)
	post("/event", `{"key":"text","text":"你好😀"}`, 204)
	post("/event", `{"key":"hold"}`, 204)
	s.watchdog.Stop()
	s.last = time.Now().Add(-3 * time.Second)
	s.expire()
	remote = "192.168.2.5:1234"
	post("/event", "{}", 403)
	remote = "192.168.1.5:1234"
	origin = "https://example.org"
	post("/event", "{}", 403)
	if len(got) != 3 || got[0].Text != "你好😀" || got[2].Key != "release" {
		t.Fatal(got)
	}
}
func TestEncoding(t *testing.T) {
	p := encode(event{Key: "text", Text: "中😀"})
	if unsafe.Sizeof(input{}) != 40 || len(p) != 6 || p[0].a != 0x4e2d0000 || p[1].b != 6 || p[2].a != 0xd83d0000 || p[4].a != 0xde000000 {
		t.Fatal(p)
	}
	if encode(event{Key: "scroll", Y: -1})[0].c != 0xffffff88 {
		t.Fatal("wheel")
	}
	if encode(event{Key: "left"})[1].b != 3 {
		t.Fatal("extended key")
	}
}
