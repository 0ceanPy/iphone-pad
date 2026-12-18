package main

import (
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func appID() string {
	if directBuild {
		return "pocketpad.direct"
	}
	return "pocketpad.https"
}

type hostService struct {
	s    *server
	http *http.Server
	page *http.Server
	url  string
	err  chan error
}

func (h *hostService) close() {
	h.s.Lock()
	h.s.closed = true
	h.s.invalidate()
	h.s.Unlock()
	h.http.Close()
	h.page.Close()
}
func (h *hostService) paired() bool {
	h.s.Lock()
	defer h.s.Unlock()
	return h.s.token != "" || len(h.s.device) > 0
}

func startHost(dir string, n *net.IPNet, apply func(event) error) (*hostService, error) {
	s := &server{network: n, direct: directBuild, apply: apply, media: systemMedia, volume: systemVolume, clipboard: systemClipboard, deviceFile: filepath.Join(dir, "device.pub")}
	if err := s.newCode(); err != nil {
		return nil, err
	}
	if err := s.loadDevice(); err != nil {
		return nil, err
	}
	port := "8443"
	if s.direct {
		port = "8080"
	}
	// Prefer the last successful port so a saved browser origin survives a restart.
	if data, err := os.ReadFile(filepath.Join(dir, "address")); err == nil {
		if ip, p, err := net.SplitHostPort(string(data)); err == nil && ip == n.IP.String() {
			port = p
		}
	}
	ln, err := listenLAN(n.IP.String(), port)
	if err != nil {
		return nil, err
	}
	s.host = ln.Addr().String()
	srv := &http.Server{Handler: s, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 8192}
	if !s.direct {
		cert, err := loadCertificate(dir, n.IP)
		if err != nil {
			ln.Close()
			return nil, err
		}
		srv.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		s.fingerprint = fmt.Sprintf("%X", sha256.Sum256(cert.Certificate[0]))
	}
	h := &hostService{s: s, http: srv, err: make(chan error, 1)}
	h.page, h.url, err = s.localPage()
	if err != nil {
		ln.Close()
		return nil, err
	}
	if err := writePrivate(filepath.Join(dir, "address"), []byte(s.host)); err != nil {
		h.page.Close()
		ln.Close()
		return nil, err
	}
	go func() {
		if s.direct {
			h.err <- srv.Serve(ln)
		} else {
			h.err <- srv.ServeTLS(ln, "", "")
		}
	}()
	return h, nil
}
