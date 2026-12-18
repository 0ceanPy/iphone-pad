//go:build darwin && cgo

package main

import (
	"slices"
	"testing"
)

func TestMacEventsWithoutPosting(t *testing.T) {
	var types []int
	m := macInput{post: func(ev macEvent) { types = append(types, macEventType(ev)) }}
	for _, tc := range []struct {
		e    event
		want []int
	}{
		{event{Key: "move", X: 4}, []int{5}},
		{event{Key: "hold"}, []int{1}},
		{event{Key: "move", Y: 5}, []int{6}},
		{event{Key: "release"}, []int{2}},
		{event{Key: "click"}, []int{1, 2}},
		{event{Key: "secondary"}, []int{3, 4}},
		{event{Key: "scroll", Y: -1}, []int{22}},
		{event{Key: "text", Text: "中😀\n"}, []int{10, 11, 10, 11, 10, 11}},
	} {
		types = nil
		if err := m.apply(tc.e); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(types, tc.want) {
			t.Fatalf("%s: %v want %v", tc.e.Key, types, tc.want)
		}
	}
	for k := range keys {
		if _, ok := macKeys[k]; !ok {
			t.Fatalf("missing %s", k)
		}
	}
}

func TestMacShortcuts(t *testing.T) {
	for name, sc := range shortcuts {
		var codes []uint16
		var flags []uint64
		var types []int
		m := macInput{post: func(ev macEvent) {
			code, flag := macKeyInfo(ev)
			codes = append(codes, code)
			flags = append(flags, flag)
			types = append(types, macEventType(ev))
		}}
		if err := m.apply(event{Key: name}); err != nil {
			t.Fatal(err)
		}
		mask := map[uint16]uint64{55: 1 << 20, 59: 1 << 18, 63: 1 << 23}[sc.macMod]
		if mask == 0 || !slices.Equal(codes, []uint16{sc.macMod, sc.macKey, sc.macKey, sc.macMod}) || !slices.Equal(flags, []uint64{mask, mask, mask, 0}) || types[1] != 10 || types[2] != 11 {
			t.Fatal(name, codes, flags, types)
		}
	}
}

func TestMacMediaAndPicker(t *testing.T) {
	for name, id := range map[string]int{"volumeUp": 0, "volumeDown": 1, "mute": 7, "playPause": 16, "next": 17, "previous": 18} {
		var types []int
		m := macInput{post: func(ev macEvent) { types = append(types, macEventType(ev)) }}
		if err := m.apply(event{Key: name}); err != nil || mediaKeys[name].mac != id || !slices.Equal(types, []int{14, 14}) {
			t.Fatal(name, types, err)
		}
	}
	for k, want := range map[string][]uint16{"switchStart": {55, 48, 48}, "switchLeft": {123, 123}, "switchRight": {124, 124}, "switchEnd": {55}, "switchCancel": {53, 53, 55}} {
		var got []uint16
		m := macInput{post: func(ev macEvent) {
			code, flags := macKeyInfo(ev)
			got = append(got, code)
			release := code == 55 && k != "switchStart"
			if release != (flags == 0) {
				t.Fatal(k, flags)
			}
		}}
		if err := m.apply(event{Key: k}); err != nil || !slices.Equal(got, want) {
			t.Fatal(k, got, err)
		}
	}
}

func TestMacFullKeyboard(t *testing.T) {
	for name, key := range keyboard {
		var codes []uint16
		var flags []uint64
		m := macInput{post: func(ev macEvent) {
			k, f := macKeyInfo(ev)
			codes = append(codes, k)
			flags = append(flags, f)
		}}
		if err := m.apply(event{Key: "chord", Text: name, X: modSystem | modShift}); err != nil {
			t.Fatal(name, err)
		}
		if !slices.Equal(codes, []uint16{56, 55, key.mac, key.mac, 55, 56}) || flags[2] != 1<<20|1<<17 || flags[5] != 0 {
			t.Fatal(name, codes, flags)
		}
	}
}
