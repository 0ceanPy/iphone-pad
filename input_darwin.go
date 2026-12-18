//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation -framework AppKit
#include <CoreGraphics/CoreGraphics.h>
CGEventRef createMediaEvent(int key, bool down);
*/
import "C"

import (
	"errors"
	"fmt"
	"os"
	"unicode/utf16"
)

var macKeys = map[string]C.CGKeyCode{
	"back": 51, "tab": 48, "enter": 36, "esc": 53, "space": 49,
	"left": 123, "up": 126, "right": 124, "down": 125, "del": 117,
}

type macEvent = C.CGEventRef

func macEventType(ev macEvent) int { return int(C.CGEventGetType(ev)) }

// The server serializes input and watchdog calls.
type macInput struct {
	dragging bool
	post     func(C.CGEventRef)
}

func (m *macInput) send(ev C.CGEventRef) error {
	if ev == 0 {
		return errors.New("CoreGraphics 无法创建输入事件")
	}
	m.post(ev)
	C.CFRelease(C.CFTypeRef(ev))
	return nil
}

func (m *macInput) key(code C.CGKeyCode, units []uint16) error {
	for _, down := range []bool{true, false} {
		ev := C.CGEventCreateKeyboardEvent(0, code, C.bool(down))
		if ev != 0 {
			C.CGEventSetFlags(ev, 0)
			if len(units) > 0 {
				C.CGEventKeyboardSetUnicodeString(ev, C.UniCharCount(len(units)), (*C.UniChar)(&units[0]))
			}
		}
		if err := m.send(ev); err != nil {
			return err
		}
	}
	return nil
}

func macKeyInfo(ev macEvent) (uint16, uint64) {
	return uint16(C.CGEventGetIntegerValueField(ev, C.kCGKeyboardEventKeycode)), uint64(C.CGEventGetFlags(ev))
}

func (m *macInput) chord(sc shortcut) error {
	var flags C.CGEventFlags
	switch sc.macMod {
	case macCommand:
		flags = C.kCGEventFlagMaskCommand
	case macControl:
		flags = C.kCGEventFlagMaskControl
	case macFn:
		flags = C.kCGEventFlagMaskSecondaryFn
	default:
		return errors.New("未知修饰键")
	}
	// Allocate every event before posting, so allocation failure cannot leave a key down.
	var events [4]macEvent
	for i, code := range []uint16{sc.macMod, sc.macKey, sc.macKey, sc.macMod} {
		ev := C.CGEventCreateKeyboardEvent(0, C.CGKeyCode(code), C.bool(i < 2))
		if ev == 0 {
			return errors.New("无法创建快捷键事件")
		}
		defer C.CFRelease(C.CFTypeRef(ev))
		if i == 3 {
			flags = 0
		}
		C.CGEventSetFlags(ev, flags)
		events[i] = ev
	}
	for _, ev := range events {
		m.post(ev)
	}
	return nil
}

func (m *macInput) switcher(action string) error {
	type stroke struct {
		key  uint16
		down bool
	}
	var steps []stroke
	switch action {
	case "switchStart":
		steps = []stroke{{macCommand, true}, {48, true}, {48, false}}
	case "switchLeft":
		steps = []stroke{{123, true}, {123, false}}
	case "switchRight":
		steps = []stroke{{124, true}, {124, false}}
	case "switchCancel":
		steps = []stroke{{53, true}, {53, false}, {macCommand, false}}
	case "switchEnd":
		steps = []stroke{{macCommand, false}}
	}
	var events []macEvent
	for _, step := range steps {
		ev := C.CGEventCreateKeyboardEvent(0, C.CGKeyCode(step.key), C.bool(step.down))
		if ev == 0 {
			return errors.New("无法创建切换事件")
		}
		defer C.CFRelease(C.CFTypeRef(ev))
		flags := C.CGEventFlags(C.kCGEventFlagMaskCommand)
		if step.key == macCommand && !step.down {
			flags = 0
		}
		C.CGEventSetFlags(ev, flags)
		events = append(events, ev)
	}
	for _, ev := range events {
		m.post(ev)
	}
	return nil
}

func (m *macInput) keyboardChord(e event) error {
	codes := chordCodes(e)
	var flags C.CGEventFlags
	masks := map[uint16]C.CGEventFlags{macCommand: C.kCGEventFlagMaskCommand, macControl: C.kCGEventFlagMaskControl, 58: C.kCGEventFlagMaskAlternate, 56: C.kCGEventFlagMaskShift}
	events := make([]macEvent, 2*len(codes))
	for i := range events {
		down := i < len(codes)
		index := min(i, len(events)-1-i)
		code := codes[index].mac
		if down {
			flags |= masks[code]
		} else {
			flags &^= masks[code]
		}
		ev := C.CGEventCreateKeyboardEvent(0, C.CGKeyCode(code), C.bool(down))
		if ev == 0 {
			return errors.New("无法创建组合键事件")
		}
		defer C.CFRelease(C.CFTypeRef(ev))
		C.CGEventSetFlags(ev, flags)
		events[i] = ev
	}
	for _, ev := range events {
		m.post(ev)
	}
	return nil
}

func (m *macInput) apply(e event) error {
	if e.Key == "chord" {
		return m.keyboardChord(e)
	}
	if key, ok := mediaKeys[e.Key]; ok {
		down := C.createMediaEvent(C.int(key.mac), true)
		up := C.createMediaEvent(C.int(key.mac), false)
		if down != 0 {
			defer C.CFRelease(C.CFTypeRef(down))
		}
		if up != 0 {
			defer C.CFRelease(C.CFTypeRef(up))
		}
		if down == 0 || up == 0 {
			return errors.New("无法创建媒体事件")
		}
		m.post(down)
		m.post(up)
		return nil
	}
	switch e.Key {
	case "switchStart", "switchLeft", "switchRight", "switchEnd", "switchCancel":
		return m.switcher(e.Key)
	}
	if sc, ok := shortcuts[e.Key]; ok {
		return m.chord(sc)
	}
	switch e.Key {
	case "text":
		for _, r := range e.Text {
			var err error
			switch r {
			case '\n':
				err = m.key(macKeys["enter"], nil)
			case '\t':
				err = m.key(macKeys["tab"], nil)
			default:
				err = m.key(0, utf16.Encode([]rune{r}))
			}
			if err != nil {
				return err
			}
		}
		return nil
	case "scroll":
		return m.send(C.CGEventCreateScrollWheelEvent2(0, C.kCGScrollEventUnitLine, 1, C.int32_t(e.Y), 0, 0))
	}
	if code, ok := macKeys[e.Key]; ok {
		return m.key(code, nil)
	}
	current := C.CGEventCreate(0)
	if current == 0 {
		return errors.New("无法获取光标位置")
	}
	pos := C.CGEventGetLocation(current)
	C.CFRelease(C.CFTypeRef(current))
	mouse := func(kind C.CGEventType, button C.CGMouseButton) error {
		return m.send(C.CGEventCreateMouseEvent(0, kind, pos, button))
	}
	switch e.Key {
	case "move":
		if e.X == 0 && e.Y == 0 {
			return nil
		}
		pos.x += C.CGFloat(e.X)
		pos.y += C.CGFloat(e.Y)
		if m.dragging {
			return mouse(C.kCGEventLeftMouseDragged, C.kCGMouseButtonLeft)
		}
		return mouse(C.kCGEventMouseMoved, C.kCGMouseButtonLeft)
	case "secondary":
		if err := mouse(C.kCGEventRightMouseDown, C.kCGMouseButtonRight); err != nil {
			return err
		}
		return mouse(C.kCGEventRightMouseUp, C.kCGMouseButtonRight)
	case "hold", "click":
		if err := mouse(C.kCGEventLeftMouseDown, C.kCGMouseButtonLeft); err != nil {
			return err
		}
		m.dragging = true
		if e.Key == "hold" {
			return nil
		}
		fallthrough
	case "release":
		if err := mouse(C.kCGEventLeftMouseUp, C.kCGMouseButtonLeft); err != nil {
			return err
		}
		m.dragging = false
		return nil
	}
	return errors.New("未知输入")
}

func main() {
	if !C.CGPreflightPostEventAccess() {
		fmt.Println("请在「系统设置 > 隐私与安全性 > 辅助功能」允许启动本程序的终端或系统提示的程序，然后重新运行。")
		C.CGRequestPostEventAccess()
		os.Exit(1)
	}
	m := macInput{post: func(ev C.CGEventRef) { C.CGEventPost(C.kCGHIDEventTap, ev) }}
	if err := run(func(e event) error {
		if !C.CGPreflightPostEventAccess() {
			return errors.New("缺少辅助功能权限")
		}
		return m.apply(e)
	}); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
