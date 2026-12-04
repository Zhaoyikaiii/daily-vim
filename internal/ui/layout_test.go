package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestExerciseLayoutInWideAndNarrowTerminal(t *testing.T) {
	for _, tc := range []struct {
		locale, title, task, tip, hint, switchTo string
	}{
		{"en", "Replace one digit", "Set batchLimit to 60.", "Use r to replace a digit.", "Start on the final 4.", "中文"},
		{"zh", "替换一位数字", "将 batchLimit 改为 60。", "按 r 替换一位数字。", "先把光标移到末尾的 4。", "English"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			m, _ := newTestModel(t, tc.locale, 100)
			m.color = true
			m.state.Index = 3
			for i := 0; i < m.state.Index; i++ {
				m.state.Done[i] = true
			}
			m.lessons[3] = Lesson{Title: tc.title, Task: tc.task, Practice: tc.tip, Hint: tc.hint, Keys: "r0"}

			wide := renderAtSize(t, m, 176, 16)
			taskRow, taskCol := locateText(t, wide, tc.task)
			_, tipCol := locateText(t, wide, tc.tip)
			locateText(t, wide, tc.hint)
			locateText(t, wide, "r0")
			if tipCol < taskCol+ansi.StringWidth(tc.task)+4 {
				t.Fatalf("the tip should occupy a separate column beside the task:\n%s", m.View())
			}
			progressRow, _ := locateText(t, wide, "3/100")
			if progressRow == taskRow {
				t.Fatalf("course progress crowds the task:\n%s", m.View())
			}
			footerRow, _ := locateText(t, wide, tc.switchTo)
			if footerRow < 16-3 {
				t.Fatalf("shortcuts should use the bottom of the terminal, got row %d:\n%s", footerRow+1, m.View())
			}
			narrow := renderAtSize(t, m, 38, 10)
			taskRow, _ = locateText(t, narrow, tc.task)
			tipRow, _ := locateText(t, narrow, tc.tip)
			if tipRow <= taskRow {
				t.Fatalf("the narrow terminal should stack the tip below the task:\n%s", m.View())
			}
			locateText(t, narrow, tc.switchTo)
		})
	}
}

func TestFullKeySequenceReadableByScrollingNarrowTerminal(t *testing.T) {
	const width = 24
	const keys = "ciwtotalBytes<Esc>:%s/size/bytes/g<Enter>\n/println<Enter>dd"
	m, _ := newTestModel(t, "zh", 1)
	m.lessons[0] = Lesson{Task: "重命名变量。", Practice: "用 ciw 修改单词。", Hint: "从变量名开始。", Keys: keys}
	renderAtSize(t, m, width, 6)

	// Reassemble the characters a learner sees. The first row can also
	// contain a localized label, which affects where the sequence wraps.
	want := strings.Split(keys, "\n")
	seen := ""
	for len(want) > 0 {
		view := ansi.Strip(m.View())
		if view == seen {
			t.Fatalf("reached the end before seeing %q:\n%s", want[0], view)
		}
		seen = view
		for _, line := range strings.Split(view, "\n") {
			if i := strings.Index(line, "ciwtotal"); i >= 0 {
				line = line[i:]
			}
			if line != "" && strings.HasPrefix(want[0], line) {
				want[0] = strings.TrimPrefix(want[0], line)
				if want[0] == "" {
					want = want[1:]
					break
				}
			}
		}
		press(m, 'j')
	}
}

func TestEditorFocusHintStaysVisible(t *testing.T) {
	m, _ := newTestModel(t, "en", 2)
	for _, size := range []struct {
		width, height int
		resource      string
	}{{160, 16, "ui.focus.terminal"}, {38, 9, "ui.focus.terminalShort"}, {24, 6, "ui.focus.terminalTiny"}} {
		for _, key := range []rune{'L', 'l', 'L', 'l'} {
			press(m, key)
			lines := renderAtSize(t, m, size.width, size.height)
			want := m.lang.T(size.resource, "Ctrl+W → ↓")
			if !strings.Contains(want, "Ctrl+W") || !strings.Contains(want, "↓") {
				t.Fatalf("missing editor key sequence in %q", want)
			}
			locateText(t, lines, want)
		}
	}
}

func renderAtSize(t *testing.T, m *model, width, height int) []string {
	t.Helper()
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if len(lines) > height {
		t.Fatalf("used %d rows in a %d-row terminal", len(lines), height)
	}
	for i, line := range lines {
		if n := ansi.StringWidth(line); n > width {
			t.Fatalf("row %d occupies %d cells in a %d-column terminal: %q", i+1, n, width, line)
		}
	}
	return lines
}

func locateText(t *testing.T, lines []string, text string) (row, column int) {
	t.Helper()
	for i, line := range lines {
		if offset := strings.Index(line, text); offset >= 0 {
			return i, ansi.StringWidth(line[:offset])
		}
	}
	t.Fatalf("could not locate %q in terminal:\n%s", text, strings.Join(lines, "\n"))
	return 0, 0
}
