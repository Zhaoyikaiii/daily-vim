// Package ui coordinates lesson selection, save checks and rendering in the terminal.
package ui

import (
	"errors"
	"os"
	"time"

	"daily-vim/internal/assistant"
	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type Lesson = catalog.Lesson
type State = training.State

type Backend interface {
	Lessons() []Lesson
	Language() i18n.Bundle
	SetLanguage(locale string) error
	State() State
	Open(index int) error
	Reset() error
	ToggleFixed()
	Check() (passed bool, finished bool, err error)
	Feedback() string
}

type model struct {
	backend Backend
	lessons []Lesson
	state   State
	lang    i18n.Bundle
	keymap  zedkeys.Keymap
	coach   *assistant.Coach
	bridge  *assistant.Bridge

	assistantOpen  bool
	questionInput  textinput.Model
	questionIndex  int
	assistantError error
	readReplies    map[int]bool

	width, height int
	color         bool
	browsing      bool
	jumpToHint    bool
	selection     int
	number        string
	scroll        int
	maxScroll     int
	pageSize      int
	detailSize    int

	notice      notice
	transition  *passTransition
	problem     error
	checkErr    error
	languageErr error
	feedback    string
	frame       string
}

type notice struct {
	key  string
	args []any
}

func Run(b Backend, initialErr error, coach *assistant.Coach, bridge *assistant.Bridge) error {
	lang := b.Language()
	m := &model{backend: b, lessons: b.Lessons(), state: b.State(), lang: lang, keymap: coach.Keymap, coach: coach, bridge: bridge, problem: initialErr, width: 80, height: 24}
	m.initAssistant()
	if m.state.Index < 0 || m.state.Index >= len(m.lessons) || len(m.state.Done) != len(m.lessons) {
		return errors.New(lang.T("ui.error.progress"))
	}
	_, noColor := os.LookupEnv("NO_COLOR")
	m.color = !noColor
	m.draw()
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

type checkTick struct{}

func nextCheck() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg { return checkTick{} })
}

func (m *model) Init() tea.Cmd { return tea.Batch(nextCheck(), m.nextAssistant()) }
func (m *model) View() string  { return m.frame }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case *assistant.Request:
		previous := m.state.Index
		wasDone := m.state.Done[previous]
		value, err := m.coach.Handle(msg)
		m.lessons = m.backend.Lessons()
		m.state = m.backend.State()
		submission, submitted := value.(assistant.Submission)
		if !wasDone && m.state.Done[previous] || submitted && submission.Repeated {
			m.recordPass(previous, m.completed() == len(m.lessons))
		}
		if submitted && (submission.Advanced || submission.Repeated) {
			m.problem = nil
			if submission.OpenError != "" {
				m.problem = errors.New(submission.OpenError)
			}
		}
		if added, ok := value.(assistant.AddLessonsResult); ok && added.Added > 0 {
			m.transition = nil
			m.notice = notice{key: "ui.status.lessonsAdded", args: []any{added.Added}}
		}
		m.feedback = m.backend.Feedback()
		m.draw()
		msg.Respond(value, err)
		return m, m.nextAssistant()
	case checkTick:
		if !m.state.Done[m.state.Index] || m.state.Fixed || m.state.Repeating {
			changed, animation := m.check()
			if changed {
				m.draw()
			}
			return m, tea.Batch(nextCheck(), animation)
		}
		return m, nextCheck()
	case transitionTick:
		return m, m.animatePass(msg)
	case tea.WindowSizeMsg:
		m.width, m.height = max(1, msg.Width), max(1, msg.Height)
	case tea.KeyMsg:
		if m.assistantOpen {
			cmd := m.assistantKey(msg)
			m.draw()
			return m, cmd
		}
		if cmd := m.handleKey(msg.String()); cmd != nil {
			m.draw()
			return m, cmd
		}
	default:
		if m.assistantOpen {
			var cmd tea.Cmd
			m.questionInput, cmd = m.questionInput.Update(msg)
			m.draw()
			return m, cmd
		}
		return m, nil
	}
	m.draw()
	return m, nil
}

func (m *model) check() (bool, tea.Cmd) {
	previous := m.state.Index
	passed, finished, err := m.backend.Check()
	feedback := m.backend.Feedback()
	changed := passed || feedback != m.feedback
	m.feedback = feedback
	var animation tea.Cmd
	if passed {
		m.recordPass(previous, finished)
		m.transition = nil
		if err == nil && !m.state.Fixed {
			m.transition = &passTransition{from: previous, to: m.state.Index, finished: finished}
			animation = m.transition.nextTick()
		}
		// A failed launch needs an explicit retry even if later polls succeed.
		m.problem, err = err, nil
	}
	if !changed && (m.checkErr != nil || err != nil) {
		changed = i18n.LocalizeError(m.checkErr, m.lang) != i18n.LocalizeError(err, m.lang)
	}
	m.checkErr = err
	return changed, animation
}

func (m *model) recordPass(index int, finished bool) {
	m.state = m.backend.State()
	m.scroll, m.jumpToHint = 0, false
	if m.state.Fixed {
		m.notice = notice{key: "ui.fixed.repeated", args: []any{index + 1}}
		return
	}
	if finished {
		m.notice = notice{key: "ui.status.finished"}
		return
	}
	m.notice = notice{key: "ui.status.passed", args: []any{index + 1, m.state.Index + 1}}
}

func (m *model) action(err error, successKey string) {
	m.transition = nil
	m.state = m.backend.State() // A launch error can occur after the lesson was switched on disk.
	m.scroll, m.jumpToHint = 0, false
	m.feedback, m.notice, m.problem, m.checkErr = m.backend.Feedback(), notice{}, err, nil
	if err == nil {
		m.notice = notice{key: successKey}
	}
}
