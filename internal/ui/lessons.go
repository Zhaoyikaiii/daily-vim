package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) listRows() []row {
	top := (m.selection / m.pageSize) * m.pageSize
	end := min(top+m.pageSize, len(m.lessons))
	rows := make([]row, 0, end-top)
	for i := top; i < end; i++ {
		rows = append(rows, m.listItem(i))
	}
	return rows
}

func (m *model) listItem(index int) row {
	lesson := m.lessons[index]
	status := ""
	if m.state.Done[index] {
		status = "✓"
	}
	if index == m.state.Index {
		status += m.lang.T("ui.list.current")
	}
	cursor, style := " ", ""
	if index == m.selection {
		cursor, style = "›", titleStyle
	}
	return row{fmt.Sprintf("%s %03d  %s  %s  /  %s", cursor, index+1, lesson.Title, status, lesson.Topic), style}
}

func (m *model) practiceRows() []row {
	lesson := m.lessons[m.state.Index]
	b := block{width: m.width}
	b.add(fmt.Sprintf("%03d  %s", m.state.Index+1, lesson.Title), titleStyle)
	if m.problem != "" {
		b.add(m.problem, warnStyle)
	}
	if m.checkErr != "" && m.checkErr != m.problem {
		b.add(m.checkErr, warnStyle)
	}
	m.lessonPanel(&b, lesson)
	m.maxScroll = max(0, len(b.rows)-m.pageSize)
	m.scroll = min(m.maxScroll, m.scroll)
	return b.rows[m.scroll:min(len(b.rows), m.scroll+m.pageSize)]
}

func (m *model) lessonPanel(b *block, lesson Lesson) {
	switch m.panel {
	case hint:
		b.add(m.lang.T("ui.practice.hint"), titleStyle)
		b.add(lesson.Hint, "")
	case answer:
		b.add(m.lang.T("ui.practice.answer"), titleStyle)
		b.add(lesson.Keys, "")
	case goalCode:
		b.add(m.lang.T("ui.practice.goal"), titleStyle)
		b.code(lesson.Goal)
	default:
		m.instructions(b, lesson)
		b.add(m.lang.T("ui.practice.start", lesson.Line, lesson.Column), titleStyle)
		b.code(lesson.Start)
	}
}

func (m *model) instructions(b *block, lesson Lesson) {
	b.add(lesson.Topic, mutedStyle)
	b.add(lesson.Task, "")
	if m.feedback != "" {
		b.add(m.feedback, warnStyle)
	}
	if m.notice != "" {
		b.add(m.notice, okStyle)
	}
	if m.state.Done[m.state.Index] {
		b.add(m.lang.T("ui.practice.replay"), okStyle)
	} else {
		b.add(m.lang.T("ui.practice.save"), mutedStyle)
	}
	b.rows = append(b.rows, row{})
}

func (b *block) code(code string) {
	for index, line := range strings.Split(strings.TrimSuffix(code, "\n"), "\n") {
		numbered := fmt.Sprintf("%3d  %s", index+1, plainText(line))
		b.lines(ansi.Hardwrap(numbered, b.width, true), "")
	}
}
