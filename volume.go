package main

import (
	"errors"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"syscall"
)

// Bind once and retain the listener so another process cannot win a check/use race.
func listenLAN(ip, port string) (net.Listener, error) {
	ln, err := net.Listen("tcp4", net.JoinHostPort(ip, port))
	// Winsock reports WSAEADDRINUSE or WSAEACCES for an exclusive listener.
	winBusy := runtime.GOOS == "windows" && (errors.Is(err, syscall.Errno(10048)) || errors.Is(err, syscall.Errno(10013)))
	if errors.Is(err, syscall.EADDRINUSE) || winBusy {
		return net.Listen("tcp4", net.JoinHostPort(ip, "0"))
	}
	return ln, err
}

// Empty body reads the current output level. Only percentages are writable.
func (s *server) serveVolume(w http.ResponseWriter, body []byte) {
	target := -1
	if len(body) > 0 {
		v, err := strconv.Atoi(string(body))
		if err != nil || v < 0 || v > 100 {
			w.WriteHeader(400)
			return
		}
		target = v
	}
	if s.volume == nil {
		w.WriteHeader(503)
		return
	}
	s.volumeMu.Lock()
	level, err := s.volume(target)
	s.volumeMu.Unlock()
	if err != nil || level < 0 || level > 100 {
		w.WriteHeader(503)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(strconv.Itoa(level)))
}
