package main

import (
	"slices"
	"strings"
	"testing"
)

func TestWindowsShortcuts(t *testing.T) {
	expected := map[string][2]uint32{
		"desktop": {0x5b, 'D'}, "switch": {0x12, 9}, "overview": {0x5b, 9}, "search": {0x5b, 'S'},
		"copy": {17, 'C'}, "paste": {17, 'V'}, "selectAll": {17, 'A'}, "undo": {17, 'Z'},
		"find": {17, 'F'}, "save": {17, 'S'}, "newTab": {17, 'T'}, "refresh": {17, 'R'},
	}
	if len(shortcuts) != len(expected)+4 {
		t.Fatal("unexpected shortcuts")
	}
	for name, chord := range expected {
		e := event{Key: name}
		if !e.valid() || strings.Count(page, `data-key="`+name+`"`) != 1 {
			t.Fatal(name)
		}
		p := encode(e)
		if len(p) != 4 {
			t.Fatal(name, p)
		}
		for i, vk := range []uint32{chord[0], chord[1], chord[1], chord[0]} {
			var flags uint32
			if vk == 0x5b {
				flags = 1
			}
			if i >= 2 {
				flags |= 2
			}
			if p[i].kind != 1 || p[i].a != vk || p[i].b != flags {
				t.Fatal(name, p)
			}
		}
	}
}

func TestGestureChords(t *testing.T) {
	for name, want := range map[string][]uint32{
		"spacePrev": {91, 1, 17, 0, 37, 1, 37, 3, 17, 2, 91, 3},
		"spaceNext": {91, 1, 17, 0, 39, 1, 39, 3, 17, 2, 91, 3},
		"zoomIn":    {17, 0, 187, 0, 187, 2, 17, 2},
		"zoomOut":   {17, 0, 189, 0, 189, 2, 17, 2},
	} {
		e := event{Key: name}
		var got []uint32
		for _, p := range encode(e) {
			got = append(got, p.a, p.b)
		}
		if !e.valid() || !slices.Equal(got, want) {
			t.Fatal(name, got)
		}
	}
}
