package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

//go:embed nowplaying.ps1
var mediaScript string

func systemMedia(ctx context.Context, cmd string) (mediaInfo, error) {
	var m mediaInfo
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return m, err
	}
	p := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", mediaScript)
	p.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	p.Env = append(os.Environ(), "PAD_SEEK="+cmd)
	data, err := p.Output()
	if err == nil {
		err = json.Unmarshal(data, &m)
	}
	return m, err
}
