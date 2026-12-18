package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type mediaInfo struct {
	Title    string
	Artist   string
	Position float64
	Duration float64
	Playing  bool
	Seekable bool
	Cover    string
}

type mediaProvider func(context.Context, string) (mediaInfo, error)

func (s *server) serveMedia(w http.ResponseWriter, r *http.Request, body []byte, provider mediaProvider) {
	cmd := string(body)
	switch cmd {
	case "", "-10", "+10":
	default:
		v, err := strconv.Atoi(cmd)
		if err != nil || v < 0 || v > 604800 || strconv.Itoa(v) != cmd {
			w.WriteHeader(400)
			return
		}
	}
	if provider == nil || !s.mediaMu.TryLock() {
		w.WriteHeader(503)
		return
	}
	defer s.mediaMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	m, err := provider(ctx, cmd)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	if m.Duration <= 0 {
		m.Seekable = false
	}
	m.Position = max(0, min(m.Duration, m.Position))
	if len(m.Cover) > 700000 {
		m.Cover = ""
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}
