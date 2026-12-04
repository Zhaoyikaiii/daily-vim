package ui

import (
	"daily-vim/internal/assistant"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) initAssistant() {
	m.questionInput = textinput.New()
	m.questionInput.Prompt = ""
	m.questionInput.CharLimit = 1200
	m.questionIndex = -1
	m.readReplies = map[int]bool{}
}

func (m *model) nextAssistant() tea.Cmd {
	if m.bridge == nil {
		return nil
	}
	return func() tea.Msg {
		request := m.bridge.Next()
		if request == nil {
			return nil
		}
		return request
	}
}

func (m *model) assistantKey(key tea.KeyMsg) tea.Cmd {
	switch key.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		m.assistantOpen, m.scroll = false, 0
		m.questionInput.Blur()
	case "enter":
		_, m.assistantError = m.coach.Ask(m.questionInput.Value())
		if m.assistantError == nil {
			m.questionIndex = len(m.coach.Questions()) - 1
			m.questionInput.Reset()
			m.scroll = 0
		}
	case "ctrl+p", "ctrl+n":
		if len(m.coach.Questions()) > 0 {
			move := 1
			if key.String() == "ctrl+p" {
				move = -1
			}
			m.questionIndex = min(len(m.coach.Questions())-1, max(0, m.questionIndex+move))
			m.scroll = 0
		}
	case "pgup", "pgdown":
		m.scroll = min(m.maxScroll, max(0, m.scroll+m.moveBy(key.String())))
	default:
		var cmd tea.Cmd
		m.questionInput, cmd = m.questionInput.Update(key)
		return cmd
	}
	return nil
}

func (m *model) assistantRows(width int) []row {
	b := block{width: width}
	b.add(m.lang.T("ui.assistant.title"), titleStyle)
	if m.assistantError != nil {
		b.add(m.assistantError.Error(), warnStyle)
	}
	questions := m.coach.Questions()
	if m.questionIndex < 0 || len(questions) == 0 {
		b.add(m.lang.T("ui.assistant.intro"), "")
	} else {
		q := questions[m.questionIndex]
		b.add(m.lang.T("ui.assistant.question", q.ID, q.Snapshot.LessonID, q.Snapshot.Title), guideStyle)
		b.add(q.Snapshot.Question, "")
		if q.Reply == "" {
			b.add(m.lang.T("ui.assistant.pending"), keyStyle)
		} else {
			context, err := m.coach.GetContext(assistant.Target{RequestID: q.ID})
			if err != nil {
				b.add(err.Error(), warnStyle)
			} else if context.Stale {
				b.add(m.lang.T("ui.assistant.stale"), warnStyle)
			}
			b.add(m.lang.T("ui.assistant.reply"), guideStyle)
			b.add(q.Reply, "")
			m.readReplies[q.ID] = true
		}
	}
	b.add(m.lang.T("ui.assistant.prompt"), titleStyle)
	offset := m.scrollOffset(len(b.rows), m.pageSize, 0)
	return b.rows[offset:min(len(b.rows), offset+m.detailSize)]
}

func (m *model) hasUnreadReply() bool {
	if m.coach != nil {
		for _, q := range m.coach.Questions() {
			if q.Reply != "" && !m.readReplies[q.ID] {
				return true
			}
		}
	}
	return false
}
