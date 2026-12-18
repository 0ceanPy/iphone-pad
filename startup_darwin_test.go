//go:build darwin && cgo

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLoginPlist(t *testing.T) {
	data := loginPlist("/Applications/A & B.app/Contents/MacOS/PocketPad")
	if !bytes.Contains(data, []byte("A &amp; B")) || !bytes.Contains(data, []byte("--login")) {
		t.Fatal("invalid launch command")
	}
	path := filepath.Join(t.TempDir(), "launch.plist")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("plutil", "-lint", path).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
}

func TestLoginToggleInTemporaryHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if startsAtLogin() {
		t.Fatal("unexpected registration")
	}
	if err := setLogin(true); err != nil {
		t.Fatal(err)
	}
	if !startsAtLogin() {
		t.Fatal("not registered")
	}
	if err := setLogin(false); err != nil {
		t.Fatal(err)
	}
	if startsAtLogin() {
		t.Fatal("registration still exists")
	}
}
