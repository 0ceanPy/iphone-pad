package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestStream(t *testing.T) {
	_, network, _ := net.ParseCIDR("127.0.0.0/8")
	var got []event
	s := &server{direct: true, network: network, peer: "127.0.0.1", token: "secret", apply: func(e event) error { got = append(got, e); return nil }}
	srv := httptest.NewUnstartedServer(s)
	s.host = srv.Listener.Addr().String()
	srv.Start()
	defer srv.Close()
	dial := func(origin string) (*websocket.Conn, error) {
		c, _, err := websocket.DefaultDialer.Dial(s.socketOrigin()+"/stream", http.Header{"Origin": {origin}})
		return c, err
	}
	if c, err := dial("https://" + s.host); err == nil {
		c.Close()
		t.Fatal("wrong origin accepted")
	}
	open := func(secret, status string) *websocket.Conn {
		c, err := dial(s.origin())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		c.SetReadDeadline(time.Now().Add(3 * time.Second))
		if err := c.WriteMessage(websocket.TextMessage, []byte(secret)); err != nil {
			t.Fatal(err)
		}
		_, reply, err := c.ReadMessage()
		if err != nil || string(reply) != status {
			t.Fatalf("auth %q %v", reply, err)
		}
		return c
	}
	open("wrong", "unauthorized")
	s.Lock()
	s.peer = "127.0.0.2"
	s.Unlock()
	open("secret", "unauthorized")
	s.Lock()
	s.peer = "127.0.0.1"
	s.Unlock()
	c := open("secret", "ready")
	events := []event{{Key: "hold"}, {Key: "move", X: 11}, {Key: "move", X: -9}, {Key: "release"}, {Key: "text", Text: "你好😀"}, {Key: "scroll", Y: -1}, {Key: "move", X: 501}}
	for _, e := range events {
		if err := c.WriteJSON(e); err != nil {
			t.Fatal(err)
		}
	}
	for i := range events {
		want := "ok"
		if i == len(events)-1 {
			want = "error"
		}
		_, reply, err := c.ReadMessage()
		if err != nil || string(reply) != want {
			t.Fatalf("ack %d %q %v", i, reply, err)
		}
	}
	s.Lock()
	defer s.Unlock()
	if len(got) != len(events)-1 || s.held {
		t.Fatal(got)
	}
	for i, e := range got {
		if e != events[i] {
			t.Fatal(got)
		}
	}
}
