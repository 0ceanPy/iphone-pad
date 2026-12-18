//go:build !windows && !darwin

package main

import (
	"context"
	"errors"
)

func systemMedia(context.Context, string) (mediaInfo, error) {
	return mediaInfo{}, errors.New("media unavailable")
}
