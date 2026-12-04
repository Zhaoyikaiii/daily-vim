package ui

import (
	"strings"
	"unicode"

	"daily-vim/internal/i18n"

	"github.com/charmbracelet/x/ansi"
)

type row struct {
	text  string
	style string
}

func (r row) paint(color bool) string {
	if color && r.style != "" && r.text != "" {
		return "\x1b[" + r.style + "m" + r.text + "\x1b[0m"
	}
	return r.text
}

const (
	titleStyle = "1;36"
	guideStyle = "36"
	hintStyle  = "1;35"
	keyStyle   = "1;33"
	mutedStyle = "90"
	okStyle    = "32"
	warnStyle  = "33"
)

type block struct {
	width int
	rows  []row
}

func plainText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, strings.ReplaceAll(s, "\t", "    "))
}

func (b *block) add(s, style string) {
	b.lines(ansi.Wrap(plainText(s), b.width, ""), style)
}

func (b *block) lines(s, style string) {
	for _, line := range strings.Split(s, "\n") {
		b.rows = append(b.rows, row{line, style})
	}
}

func (m *model) draw() {
	width := m.contentWidth()
	rows := []row{m.header()}
	footer := m.footer(width)
	var docked bool
	if !m.browsing && !m.assistantOpen && m.roomy() {
		if m.height >= 12 {
			rule := row{strings.Repeat("─", width), mutedStyle}
			rows = append(rows, rule)
		}
		status := m.practiceStatus()
		b := block{width: width}
		b.add(status.text, status.style)
		// A long diagnostic stays in the scrollable body.
		if len(b.rows)+len(footer)+len(rows)+5 <= m.height {
			footer, docked = append(b.rows, footer...), true
		}
	}
	footer = footer[:min(len(footer), max(0, m.height-len(rows)-1))]
	m.pageSize = max(1, m.height-len(rows)-len(footer))
	var body []row
	if m.assistantOpen {
		body = m.assistantRows(width)
	} else if m.browsing {
		body = m.listRows()
	} else {
		body = m.practiceRows(width, docked)
	}
	free := max(0, m.pageSize-len(body))
	if !m.browsing && !m.assistantOpen && m.roomy() {
		rows = append(rows, make([]row, free/2)...)
		free -= free / 2
	}
	rows = append(rows, body...)
	rows = append(rows, make([]row, free)...)
	rows = append(rows, footer...)
	m.frame = m.render(rows[:min(len(rows), m.height)])
}

// Cap the reading width on large screens and give split panes a small inset.
func (m *model) contentWidth() int {
	if m.width < 60 {
		return m.width
	}
	return min(148, m.width-4)
}

func (m *model) roomy() bool { return m.width >= 60 && m.height >= 10 }

func (m *model) twoColumns() bool { return m.height >= 6 && m.contentWidth() >= 96 }

func (m *model) render(rows []row) string {
	width := m.contentWidth()
	inset := strings.Repeat(" ", (m.width-width)/2)
	lines := make([]string, len(rows))
	for i, r := range rows {
		if r.text != "" {
			lines[i] = inset + ansi.Truncate(r.paint(m.color), width, "…")
		}
	}
	return strings.Join(lines, "\n")
}

func (m *model) footer(width int) []row {
	b := block{width: width}
	m.addRecordingStatus(&b)
	if m.assistantOpen {
		m.questionInput.Width = max(1, width-1)
		m.questionInput.Placeholder = m.lang.T("ui.assistant.placeholder")
		b.rows = append(b.rows, row{m.questionInput.View(), ""})
		b.add(m.lang.T("ui.assistant.keys"), mutedStyle)
		return b.rows
	}
	if m.hasUnreadReply() {
		b.add(m.lang.T("ui.assistant.unread"), hintStyle)
	}
	if m.languageErr != nil {
		b.add(m.lang.T("ui.language.error", i18n.LocalizeError(m.languageErr, m.lang)), warnStyle)
	}
	b.rows = append(b.rows, m.terminalFocusHint(width))
	switch {
	case m.browsing:
		if m.number != "" {
			b.add(m.lang.T("ui.list.jump", m.number, len(m.lessons)), titleStyle)
		}
		b.add(m.lang.T("ui.list.navigation"), mutedStyle)
		b.add(m.lang.T("ui.list.actions"), mutedStyle)
	case m.twoColumns():
		b.add(alignEnds(m.lang.T("ui.practice.details"), m.lang.T("ui.practice.actions"), width), mutedStyle)
	case !m.roomy():
		keys := m.lang.T("ui.practice.compactKeys")
		if ansi.StringWidth(keys) > width && m.height <= 10 {
			keys = m.lang.T("ui.practice.tinyKeys")
		}
		if m.height <= 10 {
			b.rows = append(b.rows, row{keys, mutedStyle})
		} else {
			b.add(keys, mutedStyle)
		}
	default:
		b.add(m.lang.T("ui.practice.details"), mutedStyle)
		b.add(m.lang.T("ui.practice.actions"), mutedStyle)
	}
	return b.rows
}

func alignEnds(left, right string, width int) string {
	gap := width - ansi.StringWidth(left) - ansi.StringWidth(right)
	return left + strings.Repeat(" ", max(1, gap)) + right
}
