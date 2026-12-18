package main

import (
	"crypto/subtle"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func (s *server) socketOrigin() string {
	if s.direct {
		return "ws://" + s.host
	}
	return "wss://" + s.host
}

// Authenticate the first frame so the token never appears in a URL.
func (s *server) stream(w http.ResponseWriter, r *http.Request, ip string) {
	up := websocket.Upgrader{HandshakeTimeout: 3 * time.Second, CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == s.origin() }}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(32768)
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	kind, secret, err := c.ReadMessage()
	if err != nil || kind != websocket.TextMessage {
		return
	}
	reply := func(status string) error {
		c.SetWriteDeadline(time.Now().Add(2 * time.Second))
		return c.WriteMessage(websocket.TextMessage, []byte(status))
	}
	s.Lock()
	valid := !s.closed && s.token != "" && subtle.ConstantTimeCompare(secret, []byte(s.token)) == 1 && (!s.direct || ip == s.peer)
	if valid {
		if s.streams == nil {
			s.streams = make(map[*websocket.Conn]bool)
		}
		s.streams[c] = true
		defer func() { s.Lock(); delete(s.streams, c); s.Unlock() }()
	}
	s.Unlock()
	if !valid {
		reply("unauthorized")
		return
	}
	if reply("ready") != nil {
		return
	}
	c.SetReadDeadline(time.Time{})
	for {
		kind, body, err := c.ReadMessage()
		if err != nil || kind != websocket.TextMessage {
			return
		}
		s.Lock()
		if s.closed || s.token != string(secret) {
			s.Unlock()
			reply("unauthorized")
			return
		}
		if string(body) == "ping" {
			s.Unlock()
			if reply("pong") != nil {
				return
			}
			continue
		}
		status := s.dispatch(body)
		s.Unlock()
		if status != 204 {
			reply("error")
			return
		}
		if reply("ok") != nil {
			return
		}
	}
}
