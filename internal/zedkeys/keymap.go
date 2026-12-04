// Package zedkeys reads user shortcuts applicable to a Go editor in Vim Normal mode.
package zedkeys

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tidwall/jsonc"
)

type binding struct {
	action string
	depth  int
}

type Keymap struct {
	bindings   map[string]binding
	ambiguous  map[string]bool
	unreadable bool
}

// LoadUser reads the keymap at startup. A missing file uses the Vim defaults.
func LoadUser() Keymap {
	var dir string
	var err error
	if runtime.GOOS == "windows" {
		dir, err = os.UserConfigDir()
		dir = filepath.Join(dir, "Zed")
	} else {
		dir = os.Getenv("XDG_CONFIG_HOME")
		if !filepath.IsAbs(dir) {
			dir, err = os.UserHomeDir()
			dir = filepath.Join(dir, ".config")
		}
		dir = filepath.Join(dir, "zed")
	}
	if err != nil {
		return Keymap{unreadable: true}
	}
	data, err := os.ReadFile(filepath.Join(dir, "keymap.json"))
	if errors.Is(err, os.ErrNotExist) {
		return Keymap{}
	}
	if err != nil {
		return Keymap{unreadable: true}
	}
	return Parse(data)
}

// Parse keeps action names only; action arguments can contain arbitrary user data.
func Parse(data []byte) Keymap {
	var groups []struct {
		Context  string
		Bindings map[string]json.RawMessage
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if err := json.Unmarshal(jsonc.ToJSON(data), &groups); err != nil || groups == nil {
		return Keymap{unreadable: true}
	}
	m := Keymap{bindings: make(map[string]binding), ambiguous: make(map[string]bool)}
	for _, group := range groups {
		depth, certain := editorScope(group.Context)
		for chord, raw := range group.Bindings {
			key := strings.Join(strings.Fields(chord), " ")
			if !certain {
				m.ambiguous[key] = true
			} else if depth >= 0 && depth >= m.bindings[key].depth {
				m.bindings[key] = binding{actionName(raw), depth}
			}
		}
	}
	return m
}

func actionName(raw json.RawMessage) string {
	if len(raw) > 0 && raw[0] == '[' {
		var args []json.RawMessage
		if json.Unmarshal(raw, &args) != nil || len(args) == 0 {
			return ""
		}
		raw = args[0]
	}
	var name string
	_ = json.Unmarshal(raw, &name)
	return name
}

// Action returns a configured editor binding. An explicit null has an empty name.
func (m Keymap) Action(key string) (string, bool) {
	b, ok := m.bindings[key]
	return b.action, ok && !m.ambiguous[key] && b.depth >= defaultDepth(key)
}

// LessonOverride covers the Normal-mode gestures with compatibility notes.
// Users may explicitly bind a key to its default action.
func (m Keymap) LessonOverride(key string) (string, bool) {
	action, ok := m.Action(key)
	standard, supported := lessonActions[key]
	return action, ok && supported && action != standard
}

var lessonActions = map[string]string{
	"s": "vim::Substitute", "c c": "vim::SubstituteLine", "b": "vim::PreviousWordStart",
	"g g": "vim::StartOfDocument", "/": "vim::Search", "ctrl-v": "vim::ToggleVisualBlock",
}

// These built-in chords are handled by the Vim editor. A binding on an
// ancestor alone cannot replace them while the lesson editor has focus.
func defaultDepth(key string) int {
	switch key {
	case defaultDown, "g t", "g g", "/", "s", "b", "w", "e", "ctrl-v", "ctrl-q":
		return editorDepth
	default:
		return workspaceDepth
	}
}
