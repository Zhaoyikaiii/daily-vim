package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) practiceRows(width int, docked bool) []row {
	lesson := m.lessons[m.state.Index]
	title := block{width: width}
	title.add(fmt.Sprintf("%03d  %s", m.state.Index+1, lesson.Title), titleStyle)
	if m.twoColumns() {
		return m.sideBySide(title.rows, lesson, width, docked)
	}
	goal := block{width: width, rows: title.rows}
	task := lesson.Task
	if m.pageSize > 3 {
		task = m.inline("ui.practice.task", task)
	}
	goal.add(task, "1")
	guide, focus := m.guidance(width, lesson, false)
	keys := block{width: width}
	m.addKeys(&keys, lesson.Keys, false)
	m.addKeymapHints(&keys, lesson)
	guide.rows = append(keys.rows, guide.rows...)
	focus += len(keys.rows)
	if !docked {
		status := m.practiceStatus()
		guide.add(status.text, status.style)
	}
	guide.add(m.stage(), mutedStyle)
	// Pin the goal when it fits. In very short panes keep every line
	// reachable, including a goal that occupies several wrapped lines.
	pinned := min(len(goal.rows), max(0, m.pageSize-2))
	body := append(goal.rows[pinned:], guide.rows...)
	offset := m.scrollOffset(len(body), m.pageSize-pinned, len(goal.rows)-pinned+focus)
	return append(goal.rows[:pinned:pinned], body[offset:min(len(body), offset+m.detailSize)]...)
}

const columnGap = "  │  "

func (m *model) sideBySide(title []row, lesson Lesson, width int, docked bool) []row {
	leftWidth := (width - ansi.StringWidth(columnGap)) / 2
	rightWidth := width - leftWidth - ansi.StringWidth(columnGap)
	goal := block{width: leftWidth}
	goal.add(m.lang.T("ui.practice.task"), titleStyle)
	goal.add(lesson.Task, "1")
	if m.pageSize >= 8 {
		goal.rows = append(goal.rows, row{})
	}
	m.addKeys(&goal, lesson.Keys, m.pageSize >= 8)
	m.addKeymapHints(&goal, lesson)
	guide, focus := m.guidance(rightWidth, lesson, true)
	if !docked {
		status := m.practiceStatus()
		guide.add(status.text, status.style)
	}
	if m.pageSize >= 8 {
		title = append(title, row{})
	}
	title = title[:min(len(title), m.pageSize-1)]
	height := m.pageSize - len(title)
	offset := m.scrollOffset(max(len(goal.rows), len(guide.rows)), height, focus)
	left := visibleColumn(goal.rows, offset, height)
	right := visibleColumn(guide.rows, offset, height)
	for i := 0; i < max(len(left), len(right)); i++ {
		var a, b row
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		padding := strings.Repeat(" ", leftWidth-ansi.StringWidth(a.text))
		gap := row{columnGap, mutedStyle}
		title = append(title, row{text: a.paint(m.color) + padding + gap.paint(m.color) + b.paint(m.color)})
	}
	return title
}

func visibleColumn(rows []row, offset, height int) []row {
	start := min(offset, max(0, len(rows)-height))
	return rows[start:min(len(rows), start+height)]
}

func (m *model) guidance(width int, lesson Lesson, columns bool) (block, int) {
	b := block{width: width}
	if columns {
		b.add(m.lang.T("ui.practice.tip"), guideStyle)
		b.add(lesson.Practice, "")
	} else {
		b.add(m.inline("ui.practice.tip", lesson.Practice), "")
	}
	if columns && m.pageSize >= 8 {
		b.rows = append(b.rows, row{})
	}
	focus := len(b.rows)
	if lesson.Hint != "" {
		if columns && m.pageSize >= 8 {
			b.add(m.lang.T("ui.practice.hint"), hintStyle)
			b.add(lesson.Hint, "")
		} else {
			b.add(m.inline("ui.practice.hint", lesson.Hint), hintStyle)
		}
	}
	return b, focus
}

func (m *model) addKeys(b *block, keys string, separateLabel bool) {
	if keys == "" {
		return
	}
	inline := m.inline("ui.practice.keys", keys)
	if separateLabel || strings.ContainsRune(keys, '\n') || ansi.StringWidth(inline) > b.width {
		b.add(m.lang.T("ui.practice.keys"), keyStyle)
	} else {
		keys = inline
	}
	// Spaces in a Vim sequence can be literal keystrokes.
	b.lines(ansi.Hardwrap(plainText(keys), b.width, true), keyStyle)
}

func (m *model) inline(label, text string) string {
	return m.lang.T("ui.practice.inline", m.lang.T(label), text)
}

func (m *model) scrollOffset(length, height, focus int) int {
	m.detailSize = height
	m.maxScroll = max(0, length-height)
	if m.jumpToHint {
		m.scroll = focus
		m.jumpToHint = false
	}
	m.scroll = min(m.scroll, m.maxScroll)
	return m.scroll
}
