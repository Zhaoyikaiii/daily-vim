package ui

import (
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) handleKey(key string) tea.Cmd {
	m.languageErr = nil
	switch {
	case key == "ctrl+c":
		return tea.Quit
	case key == "L":
		m.switchLanguage()
	case key == "f":
		m.toggleFixed()
	case key == "n":
		m.openLesson((m.state.Index + 1) % len(m.lessons))
	case key == "N":
		m.openLesson((m.state.Index + len(m.lessons) - 1) % len(m.lessons))
	case key == "q":
		return tea.Quit
	case key == "a" && m.coach != nil:
		m.assistantOpen, m.scroll = true, 0
		m.questionIndex = len(m.coach.Questions()) - 1
		return m.questionInput.Focus()
	case m.browsing:
		m.browseKey(key)
	default:
		m.practiceKey(key)
	}
	return nil
}

func (m *model) toggleFixed() {
	if m.browsing && m.number != "" && !m.validNumber() {
		return
	}
	// In the list, f starts fixed practice on the highlighted lesson. Moving
	// an existing pin to another lesson keeps fixed mode enabled.
	keepFixed := m.browsing && m.selection != m.state.Index && m.state.Fixed
	if m.browsing {
		index := m.selection
		m.openLesson(index)
		if m.state.Index != index || m.problem != nil {
			return
		}
	}
	if !keepFixed {
		m.backend.ToggleFixed()
	}
	m.state = m.backend.State()
	m.transition = nil
	m.scroll, m.jumpToHint = 0, false
	key := "ui.fixed.disabled"
	if m.state.Fixed {
		key = "ui.fixed.enabled"
	}
	m.notice = notice{key: key}
}

func (m *model) switchLanguage() {
	next := "zh"
	if m.lang.Locale == "zh" {
		next = "en"
	}
	if err := m.backend.SetLanguage(next); err != nil {
		m.languageErr = err
		return
	}
	m.lang = m.backend.Language()
	m.lessons = m.backend.Lessons()
	m.feedback = m.backend.Feedback()
}

func (m *model) practiceKey(key string) {
	switch key {
	case "l", "tab":
		m.openList()
	case "h":
		m.jumpToHint = true
	case "e":
		m.openLesson(m.state.Index)
	case "r":
		m.action(m.backend.Reset(), "ui.status.reset")
	case "esc":
		m.scroll = 0
	default:
		if isDigit(key) {
			m.openList()
			m.typeDigit(key)
		} else {
			m.scroll = min(m.maxScroll, max(0, m.scroll+m.moveBy(key)))
		}
	}
}

func (m *model) openList() {
	m.browsing, m.selection, m.number = true, m.state.Index, ""
}

func (m *model) openLesson(index int) {
	m.action(m.backend.Open(index), "ui.status.opened")
	m.browsing, m.number = false, ""
}

func (m *model) moveBy(key string) int {
	page := m.pageSize
	if !m.browsing {
		page = max(1, m.detailSize)
	}
	switch key {
	case "down", "j":
		return 1
	case "up", "k":
		return -1
	case "pgdown", "ctrl+d":
		return page
	case "pgup", "ctrl+u":
		return -page
	}
	return 0
}

func (m *model) browseKey(key string) {
	switch key {
	case "esc", "tab", "l":
		m.browsing = false
	case "enter":
		if m.number == "" || m.validNumber() {
			m.openLesson(m.selection)
		}
	case "backspace", "ctrl+h":
		if len(m.number) > 0 {
			m.setNumber(m.number[:len(m.number)-1])
		}
	case "home":
		m.selection, m.number = 0, ""
	case "end":
		m.selection, m.number = len(m.lessons)-1, ""
	default:
		if isDigit(key) {
			m.typeDigit(key)
		} else if move := m.moveBy(key); move != 0 {
			m.selection, m.number = min(len(m.lessons)-1, max(0, m.selection+move)), ""
		}
	}
}

func isDigit(key string) bool { return len(key) == 1 && key[0] >= '0' && key[0] <= '9' }

func (m *model) typeDigit(key string) {
	if len(m.number) >= len(strconv.Itoa(len(m.lessons))) {
		m.number = ""
	}
	m.setNumber(m.number + key)
}

func (m *model) validNumber() bool {
	n, _ := strconv.Atoi(m.number)
	return n >= 1 && n <= len(m.lessons)
}

func (m *model) setNumber(s string) {
	m.number = s
	if m.validNumber() {
		n, _ := strconv.Atoi(s)
		m.selection = n - 1
	}
}
