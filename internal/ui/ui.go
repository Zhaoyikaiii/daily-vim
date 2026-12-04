// Package ui coordinates lesson selection, save checks and rendering in the terminal.
package ui

import (
	"errors"
	"os"
	"time"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/training"

	tea "github.com/charmbracelet/bubbletea"
)

type Lesson = catalog.Lesson
type State = training.State

type Backend interface {
	Lessons() []Lesson
	State() State
	Open(index int) error
	Reset() error
	Check() (passed bool, finished bool, err error)
	Feedback() string
}

type panel int

const (
	taskOnly panel = iota
	hint
	answer
)

type model struct {
	backend Backend
	lessons []Lesson
	state   State
	lang    i18n.Bundle

	width, height int
	color         bool
	browsing      bool
	confirmReset  bool
	panel         panel
	revealPanel   bool
	selection     int
	number        string
	scroll        int
	maxScroll     int
	pageSize      int
	detailSize    int

	notice   string
	problem  string
	checkErr string
	feedback string
	frame    string
}

func Run(b Backend, initialErr error, lang i18n.Bundle) error {
	m := &model{backend: b, lessons: b.Lessons(), state: b.State(), lang: lang, width: 80, height: 24}
	if m.state.Index < 0 || m.state.Index >= len(m.lessons) || len(m.state.Done) != len(m.lessons) {
		return errors.New(lang.T("ui.error.progress"))
	}
	_, noColor := os.LookupEnv("NO_COLOR")
	m.color = !noColor
	if initialErr != nil {
		m.problem = initialErr.Error()
	}
	m.draw()
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

type checkTick struct{}

func nextCheck() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg { return checkTick{} })
}

func (m *model) Init() tea.Cmd { return nextCheck() }
func (m *model) View() string  { return m.frame }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case checkTick:
		if !m.confirmReset && !m.state.Done[m.state.Index] && m.check() {
			m.draw()
		}
		return m, nextCheck()
	case tea.WindowSizeMsg:
		m.width, m.height = max(1, msg.Width), max(1, msg.Height)
	case tea.KeyMsg:
		if cmd := m.handleKey(msg.String()); cmd != nil {
			return m, cmd
		}
	default:
		return m, nil
	}
	m.draw()
	return m, nil
}

func (m *model) check() bool {
	previous := m.state.Index
	passed, finished, err := m.backend.Check()
	feedback := m.backend.Feedback()
	changed := passed || feedback != m.feedback
	m.feedback = feedback
	nextErr := ""
	if passed {
		m.recordPass(previous, finished)
	}
	if err != nil {
		if passed {
			// A failed launch needs an explicit retry even if later polls succeed.
			m.problem = err.Error()
		} else {
			nextErr = err.Error()
		}
	}
	changed = changed || m.checkErr != nextErr
	m.checkErr = nextErr
	return changed
}

func (m *model) recordPass(index int, finished bool) {
	m.state = m.backend.State()
	m.scroll, m.panel, m.problem = 0, taskOnly, ""
	if finished {
		m.notice = m.lang.T("ui.status.finished")
		return
	}
	m.notice = m.lang.T("ui.status.passed", index+1, m.state.Index+1)
}

func (m *model) action(err error, successKey string) {
	m.state = m.backend.State() // A launch error can occur after the lesson was switched on disk.
	m.scroll, m.panel = 0, taskOnly
	m.feedback, m.notice, m.problem, m.checkErr = m.backend.Feedback(), "", "", ""
	if err != nil {
		m.problem = err.Error()
	} else {
		m.notice = m.lang.T(successKey)
	}
}
