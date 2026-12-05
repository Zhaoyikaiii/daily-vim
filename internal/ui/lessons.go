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
		if m.state.Fixed {
			status += " · " + m.lang.T("ui.list.fixed")
		}
	}
	cursor, style := " ", ""
	if index == m.selection {
		cursor, style = "›", titleStyle
	}
	return row{fmt.Sprintf("%s %03d  %s  %s  /  %s", cursor, index+1, lesson.Title, status, lesson.Topic), style}
}
