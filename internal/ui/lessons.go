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
	details := block{width: m.width}
	switch m.panel {
	case hint:
		details.add(m.lang.T("ui.practice.hint")+"  "+lesson.Hint, "")
	case answer:
		details.add(m.lang.T("ui.practice.answer"), titleStyle)
		details.add(lesson.Keys, "")
	}
	return m.layoutPractice(task.rows, details.rows)
}

// The task stays above the scrolling details. When the terminal cannot hold
// an entire long task, its remaining lines become the first scrollable rows.
func (m *model) layoutPractice(task, details []row) []row {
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
			details = append(details, line)
		}
	}
	body = append(body, details...)
	m.detailSize = m.pageSize - len(pinned)
	m.maxScroll = max(0, len(body)-m.detailSize)
	m.scroll = min(m.maxScroll, m.scroll)
	return append(pinned, body[m.scroll:min(len(body), m.scroll+m.detailSize)]...)
}
