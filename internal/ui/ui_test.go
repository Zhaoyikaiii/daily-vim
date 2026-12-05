package ui

import (
	"strings"
	"testing"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"

	tea "github.com/charmbracelet/bubbletea"
)

type testBackend struct {
	state        State
	lang         i18n.Bundle
	lessons      []Lesson
	switchErr    error
	feedbackLine int
	opens        int
	checks       int
	resets       int
}

func (b *testBackend) State() State          { return b.state }
func (b *testBackend) Language() i18n.Bundle { return b.lang }
func (b *testBackend) ToggleFixed() {
	b.state.Fixed = !b.state.Fixed
	b.state.Repeating = true
}
func (b *testBackend) SetLanguage(locale string) error {
	if b.switchErr != nil {
		return b.switchErr
	}
	lang, err := i18n.Load(locale)
	if err != nil {
		return err
	}
	lessons, err := catalog.Load(locale)
	if err != nil {
		return err
	}
	b.lang, b.lessons = lang, lessons[:len(b.state.Done)]
	return nil
}
func (b *testBackend) Feedback() string {
	if b.feedbackLine == 0 {
		return ""
	}
	return b.lang.T("check.difference", b.feedbackLine)
}
func (b *testBackend) Lessons() []Lesson { return b.lessons }
func (b *testBackend) Open(i int) error {
	b.opens++
	if i != b.state.Index {
		b.state.Repeating = false
	}
	b.state.Index = i
	return nil
}
func (b *testBackend) Reset() error {
	b.resets++
	b.state.Done[b.state.Index] = false
	b.state.Repeating = false
	return nil
}
func (b *testBackend) Check() (bool, bool, error) {
	b.checks++
	b.state.Done[b.state.Index] = true
	if b.state.Fixed {
		b.state.Repeating = true
		return true, false, nil
	}
	b.state.Repeating = false
	if b.state.Index+1 == len(b.state.Done) {
		return true, true, nil
	}
	b.state.Index++
	return true, false, nil
}

func newTestModel(t *testing.T, locale string, count int) (*model, *testBackend) {
	t.Helper()
	lang, err := i18n.Load(locale)
	if err != nil {
		t.Fatal(err)
	}
	b := &testBackend{lang: lang, lessons: make([]Lesson, count), state: State{Done: make([]bool, count)}}
	m := &model{backend: b, state: b.state, lang: lang, lessons: b.Lessons(), width: 80, height: 20}
	m.draw()
	return m, b
}

func press(m *model, key rune) {
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
}

func TestResetImmediatelyRestartsCurrentLesson(t *testing.T) {
	m, b := newTestModel(t, "en", 3)
	b.state.Index = 1
	b.state.Done[0], b.state.Done[1] = true, true
	m.state = b.State()
	press(m, 'r')
	if b.resets != 1 || m.state.Index != 1 || !m.state.Done[0] || m.state.Done[1] || m.state.Done[2] {
		t.Fatalf("single reset changed unexpected progress: %+v, resets %d", m.state, b.resets)
	}
	if !strings.Contains(m.View(), m.lang.T("ui.status.reset")) {
		t.Fatal("missing reset status", m.View())
	}
	m.Update(checkTick{})
	if m.state.Index != 2 || !strings.Contains(m.View(), "Lesson 002 passed") {
		t.Fatal("did not advance to the next lesson")
	}
	m.Update(checkTick{})
	m.Update(checkTick{})
	if b.checks != 2 || !strings.Contains(m.View(), "Course complete") {
		t.Fatal("a completed lesson was rechecked")
	}
}

func TestNumberJumpFromPracticeInShortPane(t *testing.T) {
	m, b := newTestModel(t, "zh", 100)
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 8})
	for _, r := range "100" {
		press(m, r)
	}
	if m.selection != 99 || !strings.Contains(m.View(), "› 100") {
		t.Fatal("typed lesson number is not selected and visible")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.browsing || b.state.Index != 99 {
		t.Fatal("did not open the typed lesson")
	}
}

func TestLocalizedPanels(t *testing.T) {
	for _, tc := range []struct {
		locale, hint, catalog, reset string
	}{
		{"en", "Hint", "Lessons", "Starting code restored"},
		{"zh", "提示", "题库", "已恢复起始代码"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			m, _ := newTestModel(t, tc.locale, 1)
			m.lessons[0].Hint = tc.hint
			for _, step := range []struct {
				key  rune
				want string
			}{{'h', tc.hint}, {'l', tc.catalog}, {'l', tc.hint}, {'r', tc.reset}} {
				press(m, step.key)
				if !strings.Contains(m.View(), step.want) {
					t.Fatalf("pressing %c did not show %q", step.key, step.want)
				}
			}
		})
	}
}
