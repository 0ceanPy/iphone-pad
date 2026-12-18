package main

import "unicode/utf16"

// Win64 INPUT has an 8-byte header and a 32-byte union.
type input struct {
	kind           uint32
	_              uint32
	a, b, c, flags uint32
	_              [16]byte
}

func encode(e event) []input {
	var out []input
	key := func(code, flags uint32) {
		out = append(out, input{kind: 1, a: code, b: flags}, input{kind: 1, a: code, b: flags | 2})
	}
	if media, ok := mediaKeys[e.Key]; ok {
		key(media.win, 1)
		return out
	}
	if sc, ok := shortcuts[e.Key]; ok {
		var flags uint32
		if sc.winMod == winLogo {
			flags = 1
		}
		out = append(out, input{kind: 1, a: sc.winMod, b: flags})
		if e.Key == "spacePrev" || e.Key == "spaceNext" {
			out = append(out, input{kind: 1, a: winCtrl})
			key(sc.winKey, 1)
			out = append(out, input{kind: 1, a: winCtrl, b: 2})
		} else {
			key(sc.winKey, 0)
		}
		return append(out, input{kind: 1, a: sc.winMod, b: flags | 2})
	}
	switch e.Key {
	case "chord":
		codes := chordCodes(e)
		for _, code := range codes {
			var flags uint32
			if code.extended {
				flags = 1
			}
			out = append(out, input{kind: 1, a: code.win, b: flags})
		}
		for i := len(codes) - 1; i >= 0; i-- {
			up := out[i]
			up.b |= 2
			out = append(out, up)
		}
	case "switchStart":
		out = append(out, input{kind: 1, a: winAlt})
		key(9, 0)
	case "switchLeft":
		key(37, 1)
	case "switchRight":
		key(39, 1)
	case "switchCancel", "switchEnd":
		if e.Key == "switchCancel" {
			key(27, 0)
		}
		out = append(out, input{kind: 1, a: winAlt, b: 2})
	case "move":
		out = append(out, input{a: uint32(e.X), b: uint32(e.Y), flags: 1})
	case "scroll":
		out = append(out, input{c: uint32(e.Y * 120), flags: 0x800})
	case "click":
		out = append(out, input{flags: 2}, input{flags: 4})
	case "secondary":
		out = append(out, input{flags: 8}, input{flags: 16})
	case "hold":
		out = append(out, input{flags: 2})
	case "release":
		out = append(out, input{flags: 4})
	case "text":
		for _, u := range utf16.Encode([]rune(e.Text)) {
			if u == 10 {
				key(13, 0)
			} else {
				key(uint32(u)<<16, 4)
			}
		}
	default:
		vk := keys[e.Key]
		var flags uint32
		if vk >= 37 && vk <= 46 {
			flags = 1
		}
		key(uint32(vk), flags)
	}
	return out
}
