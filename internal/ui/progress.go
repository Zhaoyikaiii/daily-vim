package ui

import (
	"strings"

	"daily-vim/internal/i18n"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) completed() int {
	count := 0
	for _, done := range m.state.Done {
		if done {
			count++
		}
	}
	return count
}

func (m *model) header() row {
	width := m.contentWidth()
	if m.transition != nil {
		return m.passHeader(width)
	}
	done, total := m.completed(), len(m.lessons)
	title := m.lang.T("ui.header.practice")
	if m.browsing {
		title = m.lang.T("ui.header.catalog")
	} else if m.twoColumns() {
		title += "   /   " + m.stage()
	}
	count := m.lang.T("ui.header.count", done, total)
	if m.state.Fixed {
		label := m.lang.T("ui.fixed.label", m.state.Index+1)
		count = label + " · " + count
		if ansi.StringWidth(count) > width {
			count = ansi.Truncate(label, width, "")
		}
	}
	compact := title + "  " + count
	if ansi.StringWidth(compact) > width {
		return row{count, titleStyle}
	}
	barWidth := min(24, width-ansi.StringWidth(compact)-4)
	if barWidth < 4 {
		return row{compact, titleStyle}
	}
	fill := done * barWidth / total
	if done > 0 && fill == 0 {
		fill = 1
	}
	bar := "[" + strings.Repeat("=", fill) + strings.Repeat("-", barWidth-fill) + "]"
	return row{alignEnds(title, bar+"  "+count, width), titleStyle}
}

// Consecutive lessons with the same localized topic form a learning stage.
func (m *model) stage() string {
	stage, total := 0, 0
	for i, lesson := range m.lessons {
		if i == 0 || lesson.Topic != m.lessons[i-1].Topic {
			total++
		}
		if i == m.state.Index {
			stage = total
		}
	}
	return m.lang.T("ui.practice.stage", stage, total, m.lessons[m.state.Index].Topic)
}

func (m *model) practiceStatus() row {
	switch {
	case m.problem != nil:
		return row{i18n.LocalizeError(m.problem, m.lang), warnStyle}
	case m.checkErr != nil:
		return row{i18n.LocalizeError(m.checkErr, m.lang), warnStyle}
	case m.feedback != "":
		return row{m.lang.T("ui.status.mismatch", m.feedback), warnStyle}
	case m.notice.key == "ui.status.lessonsAdded":
		return row{m.lang.T(m.notice.key, m.notice.args...), okStyle}
	case m.notice.key == "ui.fixed.enabled" || m.notice.key == "ui.fixed.disabled" || m.notice.key == "ui.fixed.repeated":
		return row{m.lang.T(m.notice.key, m.notice.args...), okStyle}
	case m.state.Fixed:
		if m.notice.key != "" && m.notice.key != "ui.status.finished" {
			return row{m.lang.T(m.notice.key, m.notice.args...), okStyle}
		}
		return row{m.lang.T("ui.fixed.enabled"), okStyle}
	case m.state.Done[m.state.Index] && m.completed() == len(m.lessons):
		return row{m.lang.T("ui.status.finished"), okStyle}
	case m.state.Done[m.state.Index]:
		return row{m.lang.T("ui.practice.replay"), okStyle}
	case m.notice.key != "":
		return row{m.lang.T(m.notice.key, m.notice.args...), okStyle}
	case m.width < 55:
		return row{m.lang.T("ui.status.waitingShort"), mutedStyle}
	default:
		return row{m.lang.T("ui.status.waiting"), mutedStyle}
	}
}
