package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAlternatePort(t *testing.T) {
	busy, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, port, _ := net.SplitHostPort(busy.Addr().String())
	alt, err := listenLAN("127.0.0.1", port)
	if err != nil {
		t.Fatal(err)
	}
	defer alt.Close()
	if busy.Addr().String() == alt.Addr().String() {
		t.Fatal("port collision")
	}
	for _, direct := range []bool{true, false} {
		s := server{host: alt.Addr().String(), direct: direct, qr: "secret"}
		if !strings.Contains(s.pairingURL(), s.host+"/#pair=") || !strings.HasSuffix(s.socketOrigin(), s.host) {
			t.Fatal(s.pairingURL())
		}
	}
}
func TestVolumeControl(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	level := 31
	s := server{host: "192.168.1.2:8080", network: network, direct: true, token: "test", peer: "192.168.1.3", volume: func(v int) (int, error) {
		if v >= 0 {
			level = v
		}
		return level, nil
	}}
	check := func(body, token, ip string, want int, text string) {
		t.Helper()
		r := httptest.NewRequest("POST", "/volume", strings.NewReader(body))
		r.Host = s.host
		r.RemoteAddr = ip + ":3210"
		r.Header.Set("Origin", s.origin())
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want || w.Body.String() != text {
			t.Fatal(body, w.Code, w.Body.String())
		}
	}
	check("90", "bad", s.peer, 401, "")
	check("90", "test", "192.168.1.4", 403, "")
	for _, bad := range []string{"-1", "101", "5.5", "abc"} {
		check(bad, "test", s.peer, 400, "")
	}
	check("", "test", s.peer, 200, "31")
	for _, v := range []string{"0", "76", "100"} {
		check(v, "test", s.peer, 200, v)
	}
	s.volume = nil
	check("", "test", s.peer, 503, "")
}
