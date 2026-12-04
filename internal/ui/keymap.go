package ui

import (
	"daily-vim/internal/zedkeys"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) terminalFocusHint(width int) row {
	chord, directional := m.keymap.Focus()
	if chord == "" {
		return row{m.lang.T("ui.focus.palette"), guideStyle}
	}
	label := "ui.focus.direct"
	if directional {
		label = "ui.focus.terminal"
	}
	keys := zedkeys.Display(chord)
	for _, suffix := range []string{"", "Short", "Tiny"} {
		hint := m.lang.T(label+suffix, keys)
		if ansi.StringWidth(hint) <= width {
			return row{hint, guideStyle}
		}
	}
	return row{keys, guideStyle}
}

func (m *model) addKeymapHints(b *block, lesson Lesson) {
	for _, check := range lesson.KeyChecks {
		action, ok := m.keymap.LessonOverride(check.Key)
		if !ok {
			continue
		}
		key := zedkeys.Display(check.Key)
		if action != check.Action {
			b.add(m.lang.T("ui.keys.custom", key), warnStyle)
			continue
		}
		b.add(m.lang.T("ui.keys.override", key, m.lang.T("ui.action."+action)), warnStyle)
		if check.Alternative != "" && m.keymap.AlternativeAvailable(check.Alternative) {
			b.add(m.lang.T("ui.keys.alternative"), keyStyle)
			b.lines(ansi.Hardwrap(check.Alternative, b.width, true), keyStyle)
		}
	}
}
