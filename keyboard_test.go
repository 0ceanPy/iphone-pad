package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestKeyboardChords(t *testing.T) {
	if !strings.Contains(page, "function initKeyboard(") || strings.Contains(page, "__HOST_OS__") {
		t.Fatal("keyboard not embedded")
	}
	for _, id := range []string{"custom", "addShortcut", "editor", "keySelect", "clipText", "keyModes", "mods", "physical", "editMods", "textKeys", "saveShortcut", "removeShortcut"} {
		if strings.Count(page, `id="`+id+`"`) != 1 {
			t.Fatal("missing or duplicate keyboard element", id)
		}
	}
	for name, code := range keyboard {
		for mods := 0; mods <= allMods; mods++ {
			e := event{Key: "chord", Text: name, X: mods}
			if !e.valid() {
				t.Fatal(name, mods)
			}
			keys := chordCodes(e)
			p := encode(e)
			if len(p) != 2*len(keys) || p[len(keys)-1].a != code.win {
				t.Fatal(name, mods, p)
			}
			for i, k := range keys {
				down, up := p[i], p[len(p)-1-i]
				if down.a != k.win || up.a != k.win || down.kind != 1 || down.b&2 != 0 || up.b != down.b|2 || (down.b&1 != 0) != k.extended {
					t.Fatal(name, mods, p)
				}
			}
		}
	}
	for _, e := range []event{{Key: "chord", X: 16, Text: "T"}, {Key: "chord", X: -1, Text: "X"}, {Key: "chord", Text: "Ctrl"}, {Key: "chord", Text: "F13"}, {Key: "chord", Y: 1, Text: "A"}} {
		if e.valid() {
			t.Fatal(e)
		}
	}
}

func TestClipboardPermissions(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	value := "test"
	calls := 0
	s := server{host: "192.168.1.2:8080", network: network, direct: true, peer: "192.168.1.3", token: "valid", clipboard: func(v *string) (string, error) {
		calls++
		if v != nil {
			value = *v
		}
		return value, nil
	}}
	post := func(action, body, token string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "/clipboard/"+action, strings.NewReader(body))
		r.Host = s.host
		r.RemoteAddr = s.peer + ":8888"
		r.Header.Set("Origin", s.origin())
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(action, w.Code, want)
		}
		return w.Body.String()
	}
	post("read", "", "valid", 403)
	post("write", "text", "wrong", 401)
	post("write", "", "valid", 400)
	post("write", "bad\x00text", "valid", 400)
	post("write", strings.Repeat("x", clipboardLimit+1), "valid", 413)
	if calls != 0 {
		t.Fatal("access before authorization or validation")
	}
	post("write", "剪贴板\n😀", "valid", 204)
	s.allowRead = true
	if post("read", "", "valid", 200) != "剪贴板\n😀" {
		t.Fatal("text changed")
	}
	value = strings.Repeat("x", clipboardLimit+1)
	post("read", "", "valid", 413)
	value = ""
	post("read", "", "valid", 422)
	s.invalidate()
	if s.allowRead {
		t.Fatal("clipboard grant survived revocation")
	}
}
