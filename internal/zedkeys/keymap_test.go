package zedkeys

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseNormalGoEditorBindings(t *testing.T) {
	keymap := Parse([]byte(`[
		// Defaults for the whole workspace and a more specific Go binding.
		{"context":"Workspace", "bindings":{"w":"vim::Right"}},
		{"context":"Editor && mode == full && extension == go", "bindings":{
			"w":"vim::NextWordStart", "space x":["workspace::SendKeystrokes", "d d"],}},
		{"context":"VimControl && !menu && vim_mode == normal", "bindings":{
			"w":"vim::NextSubwordStart", "ctrl-v":null, "g t":"terminal_panel::ToggleFocus"}},
		/* A later ancestor or inactive view cannot replace the editor's binding. */
		{"context":"Pane", "bindings":{"w":"vim::Left"}},
		{"context":"vim_mode == insert", "bindings":{"w":"editor::Paste","j k":"vim::NormalBefore"}},
		{"context":"Terminal", "bindings":{"g t":null}},
	]`))
	for _, tc := range []struct {
		key, action string
		ok          bool
	}{
		{"w", "vim::NextSubwordStart", true},
		{"ctrl-v", "", true},
		{"space x", "workspace::SendKeystrokes", true},
		{"g t", "terminal_panel::ToggleFocus", true},
		{"j k", "", false},
	} {
		if got, ok := keymap.Action(tc.key); got != tc.action || ok != tc.ok {
			t.Errorf("Action(%q) = %q, %v; want %q, %v", tc.key, got, ok, tc.action, tc.ok)
		}
	}
}

func TestFocusResolvesActiveShortcuts(t *testing.T) {
	for _, tc := range []struct {
		name, groups, chord string
		directional         bool
	}{
		{"default", `[]`, "ctrl-w down", true},
		{"direct before down", `[{"context":"Editor", "bindings":{
			"x":"workspace::ActivatePaneDown", "g t":"terminal_panel::ToggleFocus",
			"ctrl-alt-t":"terminal_panel::ToggleFocus"}}]`, "g t", false},
		{"superseded direct", `[{"bindings":{"g t":"terminal_panel::ToggleFocus","space d":"workspace::ActivatePaneDown"}},
			{"context":"Editor","bindings":{"g t":"editor::GoToDefinition"}}]`, "space d", true},
		{"disabled default", `[{"context":"VimControl", "bindings":{"ctrl-w down":null}}]`, "", false},
		{"inactive disable", `[{"context":"Terminal", "bindings":{"ctrl-w down":null}}]`, "ctrl-w down", true},
		{"ancestor below builtin", `[{"context":"Workspace", "bindings":{"ctrl-w down":null}}]`, "ctrl-w down", true},
		{"ambiguous default", `[{"context":"future_state", "bindings":{"ctrl-w down":null}}]`, "", false},
		{"ambiguous direct", `[{"context":"Editor", "bindings":{"g t":"terminal_panel::ToggleFocus"}},
			{"context":"future_state", "bindings":{"g t":null}}]`, "ctrl-w down", true},
		{"invalid JSON", `[{"bindings":`, "", false},
		{"invalid keymap shape", `{"bindings":{}}`, "", false},
		{"null keymap", `null`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, directional := Parse([]byte(tc.groups)).Focus()
			if got != tc.chord || directional != tc.directional {
				t.Fatalf("Focus() = %q, %v; want %q, %v", got, directional, tc.chord, tc.directional)
			}
		})
	}
}

func TestLoadUserKeymap(t *testing.T) {
	config := t.TempDir()
	folder := "zed"
	if runtime.GOOS == "windows" {
		t.Setenv("AppData", config)
		folder = "Zed"
	} else {
		t.Setenv("XDG_CONFIG_HOME", config)
	}
	if chord, directional := LoadUser().Focus(); chord != "ctrl-w down" || !directional {
		t.Fatalf("missing keymap yielded %q, %v", chord, directional)
	}
	dir := filepath.Join(config, folder)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := []byte(`[{"context":"Editor", "bindings":{"g t":"terminal_panel::ToggleFocus"}}]`)
	if err := os.WriteFile(filepath.Join(dir, "keymap.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if chord, directional := LoadUser().Focus(); chord != "g t" || directional {
		t.Fatalf("user keymap yielded %q, %v", chord, directional)
	}
}
