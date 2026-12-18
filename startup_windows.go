package main

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
)

const loginKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func startsAtLogin() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, loginKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(appID())
	return err == nil
}
func setLogin(enabled bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, loginKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		return k.DeleteValue(appID())
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(appID(), `"`+exe+`" --login`)
}
func lockInstance(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}
