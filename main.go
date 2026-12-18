package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"math/big"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var markup string

//go:embed gestures.js
var gestureScript string

//go:embed nacl-fast.min.js
var naclScript string

//go:embed keyboard.js
var keyboardScript string

//go:embed remote.js
var remoteScript string

var page = strings.NewReplacer("/* remote */", remoteScript, "/* keyboard */", keyboardScript, "__HOST_OS__", runtime.GOOS, "/* gestures */", gestureScript, "/* nacl */", naclScript).Replace(markup)

type event struct {
	Key  string
	X, Y int
	Text string
}

var keys = map[string]uint16{"back": 8, "tab": 9, "enter": 13, "esc": 27, "space": 32, "left": 37, "up": 38, "right": 39, "down": 40, "del": 46}

func (e event) valid() bool {
	switch e.Key {
	case "chord":
		_, ok := keyboard[e.Text]
		return ok && e.X >= 0 && e.X <= allMods && e.Y == 0
	case "move":
		return e.X >= -500 && e.X <= 500 && e.Y >= -500 && e.Y <= 500
	case "scroll":
		return e.Y >= -10 && e.Y <= 10
	case "click", "secondary", "hold", "release", "switchStart", "switchLeft", "switchRight", "switchEnd", "switchCancel", "switchAlive":
		return true
	case "text":
		return len(e.Text) > 0 && len(e.Text) <= 4096
	}
	_, shortcutOK := shortcuts[e.Key]
	_, mediaOK := mediaKeys[e.Key]
	return mediaOK || shortcutOK || keys[e.Key] != 0
}

// Only binaries built with -tags direct serve the phone over HTTP.
var directBuild bool

func (s *server) origin() string {
	if s.direct {
		return "http://" + s.host
	}
	return "https://" + s.host
}

type server struct {
	mediaMu     sync.Mutex
	media       mediaProvider
	clipboard   func(*string) (string, error)
	allowRead   bool
	deviceFile  string
	device      []byte
	challenges  map[string]time.Time
	streams     map[*websocket.Conn]bool
	fingerprint string
	closed      bool
	direct      bool
	peer        string
	sync.Mutex
	network               *net.IPNet
	host, code, qr, token string
	attempts              int
	volumeMu              sync.Mutex
	volume                func(int) (int, error)
	apply                 func(event) error
	watchdog              *time.Timer
	held, switching       bool
	last                  time.Time
}

func (s *server) expire() {
	s.Lock()
	defer s.Unlock()
	if time.Since(s.last) < 2*time.Second {
		return
	}
	if s.switching {
		if s.apply(event{Key: "switchCancel"}) != nil {
			s.watchdog.Reset(time.Second)
			return
		}
		s.switching = false
	}
	if s.held {
		s.apply(event{Key: "release"})
		s.held = false
	}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self' "+s.socketOrigin()+"; frame-ancestors 'none'; base-uri 'none'")
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !s.network.Contains(net.ParseIP(ip)) || r.Host != s.host {
		w.WriteHeader(403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		h.Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, page)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/stream" {
		s.stream(w, r, ip)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != s.origin() {
		w.WriteHeader(403)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32768))
	if err != nil {
		w.WriteHeader(413)
		return
	}
	s.Lock()
	if s.closed {
		s.Unlock()
		w.WriteHeader(503)
		return
	}
	if r.URL.Path == "/challenge" || r.URL.Path == "/resume" {
		defer s.Unlock()
		s.resume(w, r, ip, body)
		return
	}
	if r.URL.Path == "/pair" {
		defer s.Unlock()
		if s.code == "" {
			w.WriteHeader(401)
			return
		}
		if s.attempts >= 10 {
			w.WriteHeader(429)
			return
		}
		pinOK := subtle.ConstantTimeCompare(body, []byte(s.code)) == 1
		qrOK := s.qr != "" && subtle.ConstantTimeCompare(body, []byte(s.qr)) == 1
		if s.code == "" || (!pinOK && !qrOK) {
			s.attempts++
			w.WriteHeader(401)
			return
		}
		if pub := r.Header.Get("X-Pad-Device"); pub != "" && s.deviceFile != "" {
			if err := s.remember(pub); err != nil {
				w.WriteHeader(500)
				return
			}
		}
		s.code, s.qr = "", ""
		s.token = rand.Text()
		if s.direct {
			s.peer = ip
		}
		fmt.Println("已配对，二维码与配对码已失效。")
		h.Set("Content-Type", "text/plain")
		io.WriteString(w, s.token)
		return
	}
	if s.direct && s.peer != "" && ip != s.peer {
		s.Unlock()
		w.WriteHeader(403)
		return
	}
	clip := r.URL.Path == "/clipboard/read" || r.URL.Path == "/clipboard/write"
	if (!clip && r.URL.Path != "/media" && r.URL.Path != "/event" && r.URL.Path != "/volume") || s.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
		s.Unlock()
		w.WriteHeader(401)
		return
	}
	if r.URL.Path == "/media" {
		provider := s.media
		s.Unlock()
		s.serveMedia(w, r, body, provider)
		return
	}
	if clip {
		defer s.Unlock()
		s.serveClipboard(w, r, body)
		return
	}
	if r.URL.Path == "/volume" {
		s.Unlock()
		s.serveVolume(w, body)
		return
	}
	defer s.Unlock()
	w.WriteHeader(s.dispatch(body))
}

// Call with s locked to preserve ordering with drag timeout and HTTP input.
func (s *server) dispatch(body []byte) int {
	var e event
	if json.Unmarshal(body, &e) != nil || !e.valid() {
		return 400
	}
	switch e.Key {
	case "switchStart":
		if s.held || s.switching {
			return 409
		}
	case "switchLeft", "switchRight", "switchEnd", "switchCancel", "switchAlive":
		if !s.switching {
			return 204
		}
	default:
		if s.switching {
			return 409
		}
	}
	if e.Key != "switchAlive" {
		if err := s.apply(e); err != nil {
			return 500
		}
	}
	switch e.Key {
	case "switchStart":
		s.switching = true
	case "switchEnd", "switchCancel":
		s.switching = false
	case "hold":
		s.held = true
	case "release", "click":
		s.held = false
	}
	if s.held || s.switching {
		s.last = time.Now()
		if s.watchdog == nil {
			s.watchdog = time.AfterFunc(2*time.Second, s.expire)
		} else {
			s.watchdog.Reset(2 * time.Second)
		}
	}
	return 204
}

func certificate(ip net.IP) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	now := time.Now()
	c := &x509.Certificate{SerialNumber: big.NewInt(now.UnixNano()), Subject: pkix.Name{CommonName: "Pocket Pad"}, IPAddresses: []net.IP{ip}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(300 * 24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, err
}

func (s *server) newCode() error {
	pin, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		return err
	}
	s.code = fmt.Sprintf("%08d", pin)
	s.qr = rand.Text()
	return nil
}
