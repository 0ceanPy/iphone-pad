//go:build darwin && cgo

package main

/*
#include <stdlib.h>
char *padReadText(int *oversize);
int padWriteText(const char *text);
*/
import "C"
import (
	"errors"
	"unsafe"
)

func systemClipboard(input *string) (string, error) {
	if input == nil {
		var oversize C.int
		text := C.padReadText(&oversize)
		if oversize != 0 {
			return "", errClipSize
		}
		if text == nil {
			return "", nil
		}
		defer C.free(unsafe.Pointer(text))
		return C.GoString(text), nil
	}
	text := C.CString(*input)
	defer C.free(unsafe.Pointer(text))
	if C.padWriteText(text) == 0 {
		return "", errors.New("无法写入剪贴板")
	}
	return "", nil
}
