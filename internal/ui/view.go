package ui

import (
	"strings"
	"unicode"

	"daily-vim/internal/i18n"

	"github.com/charmbracelet/x/ansi"
)

// Rows contain plain text until layout is complete, so styling never splits
// an escape sequence at the edge of a narrow terminal.
type row struct {
	text  string
	style string
}

const (
	titleStyle = "1;36"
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
	footer := m.footer()
	// Keep one body row visible even when the terminal is very short.
	footer = footer[:min(len(footer), max(1, m.height-2))]
	m.pageSize = max(1, m.height-len(footer)-1)
	rows := []row{m.header()}
	if m.browsing {
		rows = append(rows, m.listRows()...)
	} else {
		rows = append(rows, m.practiceRows()...)
	}
	if len(rows)+len(footer) < m.height {
		rows = append(rows, row{})
	}
	rows = append(rows, footer...)
	m.frame = m.render(rows[:min(len(rows), m.height)])
}

func (m *model) render(rows []row) string {
	lines := make([]string, len(rows))
	for i, row := range rows {
		line := ansi.Truncate(row.text, m.width, "…")
		if m.color && row.style != "" && line != "" {
			line = "\x1b[" + row.style + "m" + line + "\x1b[0m"
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func (m *model) footer() []row {
	b := block{width: m.width}
	if m.languageErr != nil {
		b.add(m.lang.T("ui.language.error", i18n.LocalizeError(m.languageErr, m.lang)), warnStyle)
	}
	switch {
	case m.confirmReset:
		b.add(m.lang.T("ui.reset.prompt", m.state.Index+1), warnStyle)
		b.add(m.lang.T("ui.reset.keys"), titleStyle)
	case m.browsing:
		if m.number != "" {
			b.add(m.lang.T("ui.list.jump", m.number, len(m.lessons)), titleStyle)
		}
		b.add(m.lang.T("ui.list.navigation"), mutedStyle)
		b.add(m.lang.T("ui.list.actions"), mutedStyle)
	case m.width < 55 || m.height < 12:
		// One row of controls leaves room for the task in a split terminal.
		b.rows = append(b.rows, row{m.lang.T("ui.practice.compactKeys"), mutedStyle})
	default:
		b.add(m.lang.T("ui.practice.details"), mutedStyle)
		b.add(m.lang.T("ui.practice.actions"), mutedStyle)
	}
	return b.rows
}
