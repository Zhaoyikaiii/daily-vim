package zedkeys

import (
	"sort"
	"strings"
	"unicode"
)

const (
	terminalAction = "terminal_panel::ToggleFocus"
	downAction     = "workspace::ActivatePaneDown"
	defaultDown    = "ctrl-w down"
)

// Focus prefers a direct terminal shortcut over a directional pane shortcut.
// Directional shortcuts require an open terminal immediately below the editor.
func (m Keymap) Focus() (chord string, directional bool) {
	for _, action := range []string{terminalAction, downAction} {
		var keys []string
		for k := range m.bindings {
			if a, ok := m.Action(k); ok && a == action && usableChord(k) {
				keys = append(keys, k)
			}
		}
		if len(keys) > 0 {
			sort.Slice(keys, func(i, j int) bool {
				if len(keys[i]) == len(keys[j]) {
					return keys[i] < keys[j]
				}
				return len(keys[i]) < len(keys[j])
			})
			return keys[0], action == downAction
		}
	}
	_, overridden := m.Action(defaultDown)
	if m.unreadable || overridden || m.ambiguous[defaultDown] {
		return "", false
	}
	return defaultDown, true
}

func usableChord(key string) bool {
	return key != "" && strings.IndexFunc(key, unicode.IsControl) == -1
}

// Display distinguishes keys held together from successive keystrokes.
func Display(chord string) string {
	strokes := strings.Fields(chord)
	for i, stroke := range strokes {
		parts := strings.Split(stroke, "-")
		for j, part := range parts {
			switch part {
			case "ctrl", "shift", "alt", "cmd", "super", "space", "enter", "escape", "tab":
				parts[j] = strings.ToUpper(part[:1]) + part[1:]
			case "down":
				parts[j] = "↓"
			case "up":
				parts[j] = "↑"
			case "left":
				parts[j] = "←"
			case "right":
				parts[j] = "→"
			default:
				if len(parts) > 1 {
					parts[j] = strings.ToUpper(part)
				}
			}
		}
		strokes[i] = strings.Join(parts, "+")
	}
	return strings.Join(strokes, " → ")
}
