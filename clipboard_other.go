//go:build !windows && (!darwin || !cgo)

package main

import "errors"

func systemClipboard(*string) (string, error) { return "", errors.New("clipboard unavailable") }
