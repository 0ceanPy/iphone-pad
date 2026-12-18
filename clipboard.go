package main

import (
	"bytes"
	"errors"
	"net/http"
	"unicode/utf8"
)

var errClipSize = errors.New("clipboard too large")

const clipboardLimit = 32 * 1024

// Clipboard transfers are explicit actions. Never poll or retain the text.
func (s *server) serveClipboard(w http.ResponseWriter, r *http.Request, body []byte) {
	if s.clipboard == nil {
		w.WriteHeader(503)
		return
	}
	var input *string
	switch r.URL.Path {
	case "/clipboard/read":
		if !s.allowRead {
			w.WriteHeader(403)
			return
		}
		if len(body) != 0 {
			w.WriteHeader(400)
			return
		}
	case "/clipboard/write":
		if len(body) == 0 || len(body) > clipboardLimit || !utf8.Valid(body) || bytes.IndexByte(body, 0) >= 0 {
			w.WriteHeader(400)
			return
		}
		text := string(body)
		input = &text
	default:
		w.WriteHeader(404)
		return
	}
	text, err := s.clipboard(input)
	if errors.Is(err, errClipSize) {
		w.WriteHeader(413)
		return
	}
	if err != nil {
		w.WriteHeader(503)
		return
	}
	if input != nil {
		w.WriteHeader(204)
		return
	}
	if len(text) > clipboardLimit {
		w.WriteHeader(413)
		return
	}
	if text == "" || !utf8.ValidString(text) {
		w.WriteHeader(422)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write([]byte(text))
}
