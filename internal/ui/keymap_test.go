package ui

import (
	"strings"
	"testing"

	"daily-vim/internal/catalog"
	"daily-vim/internal/zedkeys"
)

func TestUserHintsFollowLessonAndLanguage(t *testing.T) {
	m, _ := newTestModel(t, "en", 100)
	m.keymap = zedkeys.Parse([]byte(`[
		{"context":"VimControl && !menu && vim_mode == normal","bindings":{
			"g t":"terminal_panel::ToggleFocus", "s":"vim::PushSneak",
		}},
	]`))
	ls, err := catalog.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	m.lessons, m.state.Index = ls, 8
	renderAtSize(t, m, 160, 20)
	for _, text := range []string{"g → t", "sms<Esc>", "two-character search", "im<Esc>"} {
		if !strings.Contains(m.View(), text) {
			t.Fatalf("missing %q from lesson 009:\n%s", text, m.View())
		}
	}
	press(m, 'L')
	if !strings.Contains(m.View(), "用于搜索两个字符") || !strings.Contains(m.View(), "g → t") {
		t.Fatal(m.View())
	}
	press(m, 'n')
	if strings.Contains(m.View(), "im<Esc>") || strings.Contains(m.View(), "用于搜索两个字符") {
		t.Fatal("lesson-specific hint persisted after navigation")
	}
	press(m, 'l')
	renderAtSize(t, m, 38, 9)
	if !strings.Contains(m.View(), "g → t") {
		t.Fatal("missing configured shortcut in the compact lesson list", m.View())
	}
}

func TestBlockLessonRespectsOtherPersonalBindings(t *testing.T) {
	m, _ := newTestModel(t, "en", 100)
	lessons, err := catalog.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	m.lessons, m.state.Index = lessons, 56
	for _, tc := range []struct{ bindings, want, absent string }{
		{`{"ctrl-v":"editor::Paste"}`, "clipboard", "overrides"},
		{`{"ctrl-v":"editor::Paste","ctrl-q":null}`, "clipboard", "<Ctrl-q>"},
		{`{"ctrl-v":null}`, "overrides Ctrl+V", "<Ctrl-q>"},
		{`{"ctrl-v":"vim::ToggleVisualBlock"}`, "<Ctrl-v>", "Your keymap"},
	} {
		m.keymap = zedkeys.Parse([]byte(`[{"context":"Editor","bindings":` + tc.bindings + `}]`))
		renderAtSize(t, m, 160, 24)
		if !strings.Contains(m.View(), tc.want) || strings.Contains(m.View(), tc.absent) {
			t.Fatalf("wrong guidance for %s:\n%s", tc.bindings, m.View())
		}
	}
}
