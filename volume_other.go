//go:build !windows && (!darwin || !cgo)

package main

import "errors"

// Allow protocol tests on hosts without a native audio backend.
func systemVolume(int) (int, error) {
	return 0, errors.New("system volume unavailable")
}
