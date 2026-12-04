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
	task := block{width: m.width}
	task.rows = append(task.rows, row{fmt.Sprintf("%03d  %s", m.state.Index+1, plainText(lesson.Title)), titleStyle})
	task.add(m.lang.T("ui.practice.task", lesson.Task), "1")
	preview := block{width: m.width}
	m.lessonPanel(&preview, lesson)
	return m.layoutPractice(task.rows, preview.rows)
}

// The task stays above the scrolling preview. When the terminal cannot hold
// an entire long task, its remaining lines become the first scrollable rows.
func (m *model) layoutPractice(task, preview []row) []row {
	n := min(len(task), max(1, m.pageSize-1))
	pinned := task[:n:n]
	status := m.practiceStatus()
	context := block{width: m.width}
	context.add(status.text, status.style)
	context.add(m.stage(), mutedStyle)
	body := append([]row{}, task[n:]...)
	for _, line := range context.rows {
		if len(pinned)+2 <= m.pageSize && n == len(task) {
			pinned = append(pinned, line)
		} else {
			// Keep the panel content accessible on the smallest screens.
			preview = append(preview, line)
		}
	}
	body = append(body, preview...)
	m.previewSize = m.pageSize - len(pinned)
	m.maxScroll = max(0, len(body)-m.previewSize)
	m.scroll = min(m.maxScroll, m.scroll)
	return append(pinned, body[m.scroll:min(len(body), m.scroll+m.previewSize)]...)
}

func (m *model) lessonPanel(b *block, lesson Lesson) {
	switch m.panel {
	case hint:
		b.add(m.lang.T("ui.practice.hint")+"  "+lesson.Hint, "")
	case answer:
		b.add(m.lang.T("ui.practice.answer"), titleStyle)
		b.add(lesson.Keys, "")
	case goalCode:
		b.add(m.lang.T("ui.practice.goal"), titleStyle)
		b.code(lesson.Goal)
	default:
		b.add(m.lang.T("ui.practice.start", lesson.Line, lesson.Column), titleStyle)
		b.code(lesson.Start)
	}
}

func (b *block) code(code string) {
	for index, line := range strings.Split(strings.TrimSuffix(code, "\n"), "\n") {
		numbered := fmt.Sprintf("%3d  %s", index+1, plainText(line))
		b.lines(ansi.Hardwrap(numbered, b.width, true), "")
	}
}
