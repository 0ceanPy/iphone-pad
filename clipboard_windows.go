package main

import (
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	kernel32     = windows.NewLazySystemDLL("kernel32.dll")
	openBoard    = user32.NewProc("OpenClipboard")
	closeBoard   = user32.NewProc("CloseClipboard")
	emptyBoard   = user32.NewProc("EmptyClipboard")
	readBoard    = user32.NewProc("GetClipboardData")
	writeBoard   = user32.NewProc("SetClipboardData")
	createOwner  = user32.NewProc("CreateWindowExW")
	destroyOwner = user32.NewProc("DestroyWindow")
	allocBlock   = kernel32.NewProc("GlobalAlloc")
	freeBlock    = kernel32.NewProc("GlobalFree")
	lockBlock    = kernel32.NewProc("GlobalLock")
	unlockBlock  = kernel32.NewProc("GlobalUnlock")
	sizeBlock    = kernel32.NewProc("GlobalSize")
	copyWide     = kernel32.NewProc("lstrcpynW")
)

func systemClipboard(input *string) (string, error) {
	const unicodeText = 13
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// EmptyClipboard requires a valid owner. Use a message-only window.
	class, _ := windows.UTF16PtrFromString("STATIC")
	hwnd, _, err := createOwner.Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, ^uintptr(2), 0, 0, 0)
	if hwnd == 0 {
		return "", err
	}
	defer destroyOwner.Call(hwnd)
	if ok, _, err := openBoard.Call(hwnd); ok == 0 {
		return "", err
	}
	defer closeBoard.Call()
	if input == nil {
		h, _, _ := readBoard.Call(unicodeText)
		if h == 0 {
			return "", nil
		}
		size, _, _ := sizeBlock.Call(h)
		if size < 2 {
			return "", nil
		}
		ptr, _, err := lockBlock.Call(h)
		if ptr == 0 {
			return "", err
		}
		defer unlockBlock.Call(h)
		n := min(size/2, uintptr(clipboardLimit+2))
		buf := make([]uint16, n)
		if ok, _, err := copyWide.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, n); ok == 0 {
			return "", err
		}
		text := strings.ReplaceAll(windows.UTF16ToString(buf), "\r\n", "\n")
		if n == clipboardLimit+2 && buf[n-2] != 0 {
			return "", errClipSize
		}
		return text, nil
	}
	text := strings.ReplaceAll(strings.ReplaceAll(*input, "\r\n", "\n"), "\n", "\r\n")
	buf, err := windows.UTF16FromString(text)
	if err != nil {
		return "", err
	}
	h, _, err := allocBlock.Call(2, uintptr(len(buf)*2))
	if h == 0 {
		return "", err
	}
	defer func() {
		if h != 0 {
			freeBlock.Call(h)
		}
	}()
	ptr, _, err := lockBlock.Call(h)
	if ptr == 0 {
		return "", err
	}
	ok, _, err := copyWide.Call(ptr, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	unlockBlock.Call(h)
	if ok == 0 {
		return "", err
	}
	if ok, _, err := emptyBoard.Call(); ok == 0 {
		return "", err
	}
	if ok, _, err := writeBoard.Call(unicodeText, h); ok == 0 {
		return "", err
	}
	h = 0 // Ownership transferred to Windows.
	return "", nil
}
