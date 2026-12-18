package main

import (
	"context"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNowPlaying(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	calls := 0
	var s server
	s = server{host: "192.168.1.2:8080", network: network, direct: true, token: "abc", peer: "192.168.1.3", media: func(ctx context.Context, cmd string) (mediaInfo, error) {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("missing deadline")
		}
		if !s.TryLock() {
			t.Fatal("media query blocks input")
		}
		s.Unlock()
		return mediaInfo{Title: cmd, Position: 150, Duration: 100}, nil
	}}
	check := func(body, token, peer string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", "/media", strings.NewReader(body))
		r.Host = s.host
		r.RemoteAddr = peer + ":8081"
		r.Header.Set("Origin", s.origin())
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want || want == 200 && (!strings.Contains(w.Body.String(), `"Position":100`) || !strings.Contains(w.Body.String(), `"Title":"`+body+`"`)) {
			t.Fatal(body, w.Code, w.Body.String())
		}
	}
	check("", "bad", s.peer, 401)
	check("", "abc", "192.168.1.4", 403)
	for _, bad := range []string{"-1", "+5", "0;cmd", "01", "NaN", "604801", "10.2"} {
		check(bad, "abc", s.peer, 400)
	}
	s.mediaMu.Lock()
	check("", "abc", s.peer, 503)
	s.mediaMu.Unlock()
	if calls != 0 {
		t.Fatal(calls)
	}
	for _, cmd := range []string{"", "-10", "+10", "0", "123"} {
		check(cmd, "abc", s.peer, 200)
	}
	if calls != 5 {
		t.Fatal(calls)
	}
}
