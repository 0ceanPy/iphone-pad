package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMediaWindows(t *testing.T) {
	for key, vk := range map[string]uint32{"volumeUp": 0xaf, "volumeDown": 0xae, "mute": 0xad, "playPause": 0xb3, "previous": 0xb1, "next": 0xb0} {
		e := event{Key: key}
		p := encode(e)
		if !e.valid() || strings.Count(page, `data-key="`+key+`"`) < 1 || len(p) != 2 || p[0].a != vk || p[1].a != vk || p[0].b != 1 || p[1].b != 3 {
			t.Fatal(key, p)
		}
	}
	for k, want := range map[string][]uint32{
		"switchStart": {18, 0, 9, 0, 9, 2}, "switchLeft": {37, 1, 37, 3}, "switchRight": {39, 1, 39, 3},
		"switchEnd": {18, 2}, "switchCancel": {27, 0, 27, 2, 18, 2},
	} {
		var got []uint32
		for _, p := range encode(event{Key: k}) {
			got = append(got, p.a, p.b)
		}
		if !slices.Equal(got, want) {
			t.Fatal(k, got)
		}
	}
}

func TestSwitchTimeout(t *testing.T) {
	var got []string
	s := server{apply: func(e event) error { got = append(got, e.Key); return nil }}
	send := func(k string, want int) {
		s.Lock()
		defer s.Unlock()
		if status := s.dispatch([]byte(`{"key":"` + k + `"}`)); status != want {
			t.Fatal(k, status)
		}
	}
	send("switchLeft", 204)
	send("switchStart", 204)
	send("switchStart", 409)
	send("switchAlive", 204)
	send("copy", 409)
	send("switchRight", 204)
	send("switchLeft", 204)
	s.Lock()
	s.watchdog.Stop()
	s.last = time.Now().Add(-3 * time.Second)
	s.Unlock()
	s.expire()
	send("switchEnd", 204)
	send("switch", 204)
	send("switchStart", 204)
	send("switchEnd", 204)
	s.Lock()
	defer s.Unlock()
	s.watchdog.Stop()
	if s.switching || !slices.Equal(got, []string{"switchStart", "switchRight", "switchLeft", "switchCancel", "switch", "switchStart", "switchEnd"}) {
		t.Fatal(got)
	}
}
