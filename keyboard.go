package main

import (
	"runtime"
	"strconv"
)

// Browser key names follow physical US keyboard positions. Layout and input
// method are chosen by the host. Text entry remains Unicode based.
type keyCode struct {
	win      uint32
	mac      uint16
	extended bool
}

const (
	modCtrl = 1 << iota
	modAlt
	modShift
	modSystem
	allMods = modCtrl | modAlt | modShift | modSystem
)

var modifierCodes = []keyCode{
	{winCtrl, macControl, false}, {winAlt, 58, false}, {16, 56, false}, {winLogo, macCommand, true},
}

var keyboard = func() map[string]keyCode {
	m := map[string]keyCode{
		"Esc": {27, 53, false}, "Tab": {9, 48, false}, "Space": {32, 49, false}, "Enter": {13, 36, false}, "Backspace": {8, 51, false},
		"Delete": {46, 117, true}, "Insert": {45, 114, true}, "Home": {36, 115, true}, "End": {35, 119, true},
		"PageUp": {33, 116, true}, "PageDown": {34, 121, true},
		"Left": {37, 123, true}, "Up": {38, 126, true}, "Right": {39, 124, true}, "Down": {40, 125, true},
		"Minus": {0xbd, 27, false}, "Equal": {0xbb, 24, false}, "Backquote": {0xc0, 50, false},
		"BracketLeft": {0xdb, 33, false}, "BracketRight": {0xdd, 30, false}, "Backslash": {0xdc, 42, false},
		"Semicolon": {0xba, 41, false}, "Quote": {0xde, 39, false}, "Comma": {0xbc, 43, false}, "Period": {0xbe, 47, false}, "Slash": {0xbf, 44, false},
		"NumEnter": {13, 76, true}, "NumAdd": {107, 69, false}, "NumSubtract": {109, 78, false}, "NumMultiply": {106, 67, false},
		"NumDivide": {111, 75, true}, "NumDecimal": {110, 65, false}, "NumLock": {144, 71, true},
	}
	for i, mac := range []uint16{0, 11, 8, 2, 14, 3, 5, 4, 34, 38, 40, 37, 46, 45, 31, 35, 12, 15, 1, 17, 32, 9, 13, 7, 16, 6} {
		m[string(rune('A'+i))] = keyCode{uint32('A' + i), mac, false}
	}
	for i, mac := range []uint16{29, 18, 19, 20, 21, 23, 22, 26, 28, 25} {
		m[strconv.Itoa(i)] = keyCode{uint32('0' + i), mac, false}
	}
	for i, mac := range []uint16{82, 83, 84, 85, 86, 87, 88, 89, 91, 92} {
		m["Num"+strconv.Itoa(i)] = keyCode{uint32(96 + i), mac, false}
	}
	for i, mac := range []uint16{122, 120, 99, 118, 96, 97, 98, 100, 101, 109, 103, 111} {
		m["F"+strconv.Itoa(i+1)] = keyCode{uint32(112 + i), mac, false}
	}
	if runtime.GOOS == "windows" {
		m["PrintScreen"] = keyCode{win: 44, extended: true}
		m["ScrollLock"] = keyCode{win: 145}
		m["Pause"] = keyCode{win: 19}
	}
	return m
}()

// A chord is atomic. No client-controlled key-down survives the request.
func chordCodes(e event) []keyCode {
	codes := make([]keyCode, 0, 5)
	for i, code := range modifierCodes {
		if e.X&(1<<i) != 0 {
			codes = append(codes, code)
		}
	}
	return append(codes, keyboard[e.Text])
}
