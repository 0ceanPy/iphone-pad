//go:build darwin && cgo

package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"syscall"
)

func agentPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", "local."+appID()+".plist")
}

func loginPlist(exe string) []byte {
	var out bytes.Buffer
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Label</key><string>local.` + appID() + `</string><key>ProgramArguments</key><array><string>`)
	xml.EscapeText(&out, []byte(exe))
	out.WriteString(`</string><string>--login</string></array><key>RunAtLoad</key><true/><key>LimitLoadToSessionType</key><string>Aqua</string></dict></plist>`)
	return out.Bytes()
}
func startsAtLogin() bool {
	home, _ := os.UserHomeDir()
	_, err := os.Stat(agentPath(home))
	return err == nil
}
func setLogin(enabled bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := agentPath(home)
	if !enabled {
		return os.Remove(path)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return writePrivate(path, loginPlist(exe))
}
func lockInstance(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
