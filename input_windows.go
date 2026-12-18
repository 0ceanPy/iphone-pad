//go:build windows && (amd64 || arm64)

package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"syscall"

	"unsafe"
)

var sendInput = syscall.NewLazyDLL("user32.dll").NewProc("SendInput")

func inject(e event) error {
	p := encode(e)
	n, _, err := sendInput.Call(uintptr(len(p)), uintptr(unsafe.Pointer(&p[0])), unsafe.Sizeof(p[0]))
	if n != uintptr(len(p)) {
		if e.Key == "switchStart" && n > 0 {
			cleanup := []input{{kind: 1, a: 9, b: 2}, {kind: 1, a: winAlt, b: 2}}
			sendInput.Call(2, uintptr(unsafe.Pointer(&cleanup[0])), unsafe.Sizeof(cleanup[0]))
		}
		// If a partial send left the modifier down, release all remaining keys.
		if _, ok := shortcuts[e.Key]; (ok || e.Key == "chord") && n > 0 {
			// For a symmetric chord, mirror the number of successful key-downs.
			start := max(int(n), len(p)-int(n))
			sendInput.Call(uintptr(len(p)-start), uintptr(unsafe.Pointer(&p[start])), unsafe.Sizeof(p[0]))
		}
		return fmt.Errorf("SendInput %d/%d: %v", n, len(p), err)
	}
	return nil
}
func main() {
	if err := run(inject); err != nil {
		msg, _ := windows.UTF16PtrFromString(err.Error())
		title, _ := windows.UTF16PtrFromString("Pocket Pad")
		windows.MessageBox(0, msg, title, windows.MB_OK)
	}
}
