package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLanguageSwitchKeepsLessonGuidanceAndResetPrompt(t *testing.T) {
	m, backend := newTestModel(t, "en", 12)
	m.Update(checkTick{}) // Record a pass notice while the UI is still English.
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 24})
	press(m, 'L')
	lesson := m.lessons[1]
	for _, want := range []string{lesson.Task, lesson.Practice, lesson.Hint, lesson.Keys, "第 001 题已通过", "L English"} {
		if !strings.Contains(m.View(), want) {
			t.Fatalf("missing translated lesson or status %q:\n%s", want, m.View())
		}
	}
	press(m, 'r')
	press(m, 'L')
	lesson = m.lessons[1]
	if !m.confirmReset || !strings.Contains(m.View(), "Reset lesson 002?") ||
		!strings.Contains(m.View(), lesson.Hint) || !strings.Contains(m.View(), lesson.Keys) {
		t.Fatalf("switching dismissed the guidance or reset prompt:\n%s", m.View())
	}
	press(m, 'n')
	press(m, 'l')
	press(m, '1')
	press(m, '2')
	press(m, 'L')
	if !m.browsing || m.selection != 11 || m.number != "12" || !strings.Contains(m.View(), m.lessons[11].Title) {
		t.Fatalf("switching disturbed list selection or typed number:\n%s", m.View())
	}
	if m.state.Index != 1 || !m.state.Done[0] || backend.opens != 0 || backend.resets != 0 || backend.checks != 1 {
		t.Fatalf("switching edited the session: index %d, %d opens, %d resets, %d checks", m.state.Index, backend.opens, backend.resets, backend.checks)
	}
}

func TestLanguageSwitchRendersExistingErrorsAndFeedback(t *testing.T) {
	m, b := newTestModel(t, "en", 2)
	m.width = 180
	b.feedbackLine = 7
	m.problem = m.lang.Error("zed.missing", "zed")
	press(m, 'L')
	if want := m.lang.T("zed.missing", "zed"); !strings.Contains(m.View(), want) {
		t.Fatalf("editor error did not switch to Chinese: %s", m.View())
	}
	m.problem = nil
	m.draw()
	if !strings.Contains(m.View(), "已检查 · 第 7 行") {
		t.Fatalf("existing feedback did not switch to Chinese: %s", m.View())
	}
	m.checkErr = m.lang.Error("zed.missing", "custom-zed")
	press(m, 'L')
	if want := m.lang.T("zed.missing", "custom-zed"); !strings.Contains(m.View(), want) {
		t.Fatalf("check error did not switch to English: %s", m.View())
	}
}

func TestLanguageSaveFailureRemainsVisibleInLessonList(t *testing.T) {
	m, b := newTestModel(t, "en", 12)
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 9})
	for _, key := range []rune{'1', '2'} {
		press(m, key)
	}
	b.switchErr = errors.New("database is read-only")
	press(m, 'L')
	if m.lang.Locale != "en" || !m.browsing || m.number != "12" || !strings.Contains(m.View(), "Could not switch language") || !strings.Contains(m.View(), "read-only") {
		t.Fatalf("save failure was hidden or changed the active view:\n%s", m.View())
	}
	b.switchErr = nil
	press(m, 'L')
	if m.lang.Locale != "zh" || m.selection != 11 || m.languageErr != nil || !strings.Contains(m.View(), "L English") {
		t.Fatalf("could not retry the language change in the list:\n%s", m.View())
	}
	for _, key := range []rune{'l', 'L'} {
		press(m, key)
	}
	if m.browsing || !strings.Contains(m.View(), "L 中文") {
		t.Fatalf("language shortcut missing from compact practice controls:\n%s", m.View())
	}
}
