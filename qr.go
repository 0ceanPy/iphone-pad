package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/skip2/go-qrcode"
)

// The fragment stays out of the initial HTTP request and access logs.
func (s *server) pairingURL() string {
	return s.origin() + "/#pair=" + s.qr
}

func (s *server) qrHandler(host, path string) (http.Handler, error) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.URL.Path != path || r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; frame-ancestors 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.Lock()
		paired, locked := s.token != "" || len(s.device) > 0, s.attempts >= 10
		code, link, fingerprint, remembered := s.code, s.pairingURL(), s.fingerprint, len(s.device) > 0
		s.Unlock()
		fmt.Fprint(w, `<!doctype html><meta charset=utf-8><title>Pocket Pad · 配对</title>
<style>body{background:#101317;color:#f5f6fa;font:17px system-ui;text-align:center;margin:6vh auto}strong{color:#9bf3cd;letter-spacing:2px}img{width:min(90vw,57vh,492px);border-radius:16px;image-rendering:pixelated}p{color:#bfcbd4}</style>
<strong>POCKET PAD</strong>`)
		if s.direct {
			fmt.Fprint(w, "<p>HTTP 直连 · 未加密，仅限可信 Wi-Fi。请勿输入敏感信息。</p>")
		}
		fmt.Fprintf(w, "<p>%s/</p>", s.origin())
		if fingerprint != "" {
			fmt.Fprintf(w, "<p style='overflow-wrap:anywhere'>证书 SHA-256 %s</p>", fingerprint)
		}
		switch {
		case remembered:
			fmt.Fprint(w, "<h1>已记住设备</h1><p>在原手机浏览器打开上方地址即可重连。更换设备请先在托盘中撤销配对。</p>")
		case paired:
			fmt.Fprint(w, "<h1>已配对</h1><p>可关闭此页。请保持电脑端程序运行。</p>")
		case locked:
			fmt.Fprint(w, "<h1>配对已锁定</h1><p>请在托盘中重置配对。</p>")
		default:
			png, err := qrcode.Encode(link, qrcode.Medium, 492)
			if err != nil {
				return
			}
			data := base64.StdEncoding.EncodeToString(png)
			fmt.Fprintf(w, "<p>手动配对码 %s</p>", code)
			fmt.Fprintf(w, `<meta http-equiv="refresh" content="3"><h1>用 iPhone 相机扫码</h1><img alt="一次性配对二维码" src="data:image/png;base64,%s"><p>连接同一 Wi-Fi，轻点相机中的链接。</p><p>扫码即可控制这台电脑，请勿分享二维码。</p>`, data)
		}
	}), nil
}

// Only the computer can load this page. Never serve the QR on the LAN listener.
func (s *server) localPage() (*http.Server, string, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	host, path := ln.Addr().String(), "/"+rand.Text()
	handler, err := s.qrHandler(host, path)
	if err != nil {
		ln.Close()
		return nil, "", err
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second}
	go srv.Serve(ln)
	url := "http://" + host + path
	return srv, url, nil
}
func openLocal(url string) {
	cmd := exec.Command("open", url)
	if runtime.GOOS == "windows" {
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	}
	go func() {
		if err := cmd.Run(); err != nil {
			fmt.Println("请在电脑浏览器打开上方本机二维码页面。")
		}
	}()

}
