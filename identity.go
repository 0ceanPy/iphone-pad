package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pad-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Persist the certificate only for this user, mode and LAN address.
func loadCertificate(dir string, ip net.IP) (tls.Certificate, error) {
	path := filepath.Join(dir, "server.pem")
	if raw, err := os.ReadFile(path); err == nil {
		if c, err := tls.X509KeyPair(raw, raw); err == nil {
			if leaf, err := x509.ParseCertificate(c.Certificate[0]); err == nil && leaf.VerifyHostname(ip.String()) == nil && time.Until(leaf.NotAfter) > 24*time.Hour {
				return c, nil
			}
		}
	}
	c, err := certificate(ip)
	if err != nil {
		return c, err
	}
	key, err := x509.MarshalPKCS8PrivateKey(c.PrivateKey)
	if err != nil {
		return c, err
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Certificate[0]})
	data = append(data, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})...)
	return c, writePrivate(path, data)
}

func (s *server) loadDevice() error {
	data, err := os.ReadFile(s.deviceFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) != ed25519.PublicKeySize {
		return fmt.Errorf("设备记录无效")
	}
	s.device = data
	s.qr = ""
	s.code = ""
	return nil
}

func (s *server) remember(encoded string) error {
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("invalid public key")
	}
	if err := writePrivate(s.deviceFile, key); err != nil {
		return err
	}
	s.device = key
	return nil
}

// All authentication transitions run under the server lock.
func (s *server) resume(w http.ResponseWriter, r *http.Request, ip string, body []byte) {
	if len(s.device) != ed25519.PublicKeySize {
		w.WriteHeader(401)
		return
	}
	if r.URL.Path == "/challenge" {
		if s.challenges == nil {
			s.challenges = make(map[string]time.Time)
		}
		for id, until := range s.challenges {
			if time.Now().After(until) {
				delete(s.challenges, id)
			}
		}
		if len(s.challenges) >= 128 {
			w.WriteHeader(429)
			return
		}
		id := "pocket-pad-v2:" + s.origin() + ":" + ip + ":" + rand.Text()
		s.challenges[id] = time.Now().Add(20 * time.Second)
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, id)
		return
	}
	id := r.Header.Get("X-Pad-Challenge")
	until := s.challenges[id]
	delete(s.challenges, id)
	signature, err := base64.StdEncoding.DecodeString(string(body))
	prefix := "pocket-pad-v2:" + s.origin() + ":" + ip + ":"
	if err != nil || time.Now().After(until) || len(id) <= len(prefix) || id[:len(prefix)] != prefix || !ed25519.Verify(s.device, []byte(id), signature) {
		w.WriteHeader(401)
		return
	}
	if s.token == "" || (s.direct && s.peer != ip) {
		s.token = rand.Text()
	}
	if s.direct {
		s.peer = ip
	}
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, s.token)
}

func (s *server) invalidate() {
	s.allowRead = false
	s.token = ""
	s.peer = ""
	s.challenges = nil
	if s.watchdog != nil {
		s.watchdog.Stop()
	}
	if s.held {
		s.apply(event{Key: "release"})
		s.held = false
	}
	if s.switching {
		s.apply(event{Key: "switchCancel"})
		s.switching = false
	}
	for c := range s.streams {
		c.Close()
	}
}
func (s *server) forget() error {
	s.Lock()
	defer s.Unlock()
	if err := os.Remove(s.deviceFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	s.invalidate()
	s.device = nil
	s.attempts = 0
	return s.newCode()
}
