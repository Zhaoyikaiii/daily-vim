package ui

import "fmt"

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
	content := block{width: m.width}
	content.add(m.lang.T("ui.practice.tip", lesson.Practice), "")
	status := m.practiceStatus()
	content.add(status.text, status.style)
	content.add(m.stage(), mutedStyle)
	details := block{width: m.width}
	switch m.panel {
	case hint:
		details.add(m.lang.T("ui.practice.hint")+"  "+lesson.Hint, "")
	case answer:
		details.add(m.lang.T("ui.practice.answer"), titleStyle)
		details.add(lesson.Keys, "")
	}
	return m.layoutPractice(task.rows, content.rows, details.rows)
}

// Keep the task visible and allow the complete tip to scroll even in a short
// split pane. Opening a hint or a key sequence brings its beginning into view.
func (m *model) layoutPractice(task, content, details []row) []row {
	// A key sequence has a heading followed by its keys. Leave space for
	// both while that panel is open, including when the question wraps.
	panelRows := min(2, len(details))
	n := min(len(task), max(0, m.pageSize-max(1, panelRows)))
	pinned := task[:n:n]
	body := append(task[n:], content...)
	detailStart := len(body)
	body = append(body, details...)
	m.detailSize = m.pageSize - len(pinned)
	m.maxScroll = max(0, len(body)-m.detailSize)
	if m.revealPanel {
		m.scroll = max(0, detailStart+min(m.detailSize, panelRows)-m.detailSize)
		m.revealPanel = false
	}
	m.scroll = min(m.maxScroll, m.scroll)
	return append(pinned, body[m.scroll:min(len(body), m.scroll+m.detailSize)]...)
}
