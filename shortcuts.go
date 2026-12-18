package main

// Each action is a fixed chord. The phone never sends raw modifier states.
type shortcut struct {
	winMod, winKey uint32
	macMod, macKey uint16
}

const (
	winCtrl    = 0x11
	winAlt     = 0x12
	winLogo    = 0x5b
	macCommand = 55
	macControl = 59
	macFn      = 63
)

var shortcuts = map[string]shortcut{
	"spacePrev": {winLogo, 37, macControl, 123},
	"spaceNext": {winLogo, 39, macControl, 124},
	"zoomIn":    {winCtrl, 0xbb, macCommand, 24},
	"zoomOut":   {winCtrl, 0xbd, macCommand, 27},
	"desktop":   {winLogo, 'D', macFn, 103}, // Fn-F11
	"switch":    {winAlt, 9, macCommand, 48},
	"overview":  {winLogo, 9, macControl, 126},
	"search":    {winLogo, 'S', macCommand, 49},
	"copy":      {winCtrl, 'C', macCommand, 8},
	"paste":     {winCtrl, 'V', macCommand, 9},
	"selectAll": {winCtrl, 'A', macCommand, 0},
	"undo":      {winCtrl, 'Z', macCommand, 6},
	"find":      {winCtrl, 'F', macCommand, 3},
	"save":      {winCtrl, 'S', macCommand, 1},
	"newTab":    {winCtrl, 'T', macCommand, 17},
	"refresh":   {winCtrl, 'R', macCommand, 15},
}

// Windows virtual keys and macOS auxiliary control codes.
var mediaKeys = map[string]struct {
	win uint32
	mac int
}{
	"volumeUp": {0xaf, 0}, "volumeDown": {0xae, 1}, "mute": {0xad, 7},
	"playPause": {0xb3, 16}, "previous": {0xb1, 18}, "next": {0xb0, 17},
}
