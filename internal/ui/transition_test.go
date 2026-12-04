package ui

import (
	"errors"
	"strings"
	"testing"
)

type checkedDraft struct {
	*testBackend
	pass bool
	err  error
}

func (b checkedDraft) Check() (bool, bool, error) {
	if b.pass {
		passed, finished, _ := b.testBackend.Check()
		return passed, finished, b.err
	}
	return false, false, b.err
}

func TestUnpassedDraftKeepsPracticeView(t *testing.T) {
	m, b := newTestModel(t, "en", 2)
	b.feedbackLine = 3
	for _, err := range []error{nil, errors.New("cannot read draft")} {
		m.backend = checkedDraft{testBackend: b, err: err}
		m.Update(checkTick{})
		if m.transition != nil || m.state.Index != 0 || m.state.Done[0] {
			t.Fatal("unpassed draft triggered a transition")
		}
	}
}

func TestPassKeepsLaunchErrorVisible(t *testing.T) {
	m, b := newTestModel(t, "en", 2)
	m.backend = checkedDraft{testBackend: b, pass: true, err: errors.New("could not launch Zed")}
	m.Update(checkTick{})
	if m.transition != nil || !m.state.Done[0] || m.state.Index != 1 || !strings.Contains(m.View(), "could not launch Zed") {
		t.Fatalf("expected a recorded pass with a visible launch error:\n%s", m.View())
	}
}

func TestPassTransitionShowsNextLessonAndExpires(t *testing.T) {
	m, backend := newTestModel(t, "en", 2)
	m.lessons[1].Task = "Fix the port."
	m.Update(checkTick{})
	if m.transition == nil || !m.state.Done[0] || m.state.Index != 1 || !strings.Contains(m.View(), m.lessons[1].Task) {
		t.Fatalf("a pass should show the new lesson immediately:\n%s", m.View())
	}
	first := m.transition
	initial := m.View()
	initialHeader, _, _ := strings.Cut(initial, "\n")
	if !strings.Contains(initialHeader, m.lang.T("ui.pass.from", 1)) || !strings.Contains(initialHeader, m.lang.T("ui.pass.to", 2)) {
		t.Fatalf("first frame should identify the completed and next lessons: %q", initialHeader)
	}
	moved := false
	for i := 0; i < 100 && m.transition != nil; i++ {
		m.Update(transitionTick{effect: first})
		if m.transition != nil && m.View() != initial {
			moved = true
		}
	}
	if !moved || m.transition != nil || backend.checks != 1 || backend.opens != 0 {
		t.Fatalf("animation moved=%t, expired=%t, checks=%d, opens=%d", moved, m.transition == nil, backend.checks, backend.opens)
	}
	if strings.Contains(initial, "\x1b") || strings.Contains(m.View(), "\x1b") {
		t.Fatal("monochrome frame contains ANSI styling")
	}
}

func TestStaleTransitionTicksCannotReplaceTheActiveView(t *testing.T) {
	m, b := newTestModel(t, "en", 4)
	m.Update(checkTick{})
	old := m.transition
	m.Update(checkTick{})
	current := m.transition
	if old == nil || current == nil || old == current || b.checks != 2 || m.state.Index != 2 {
		t.Fatal("a second pass did not advance independently of the first animation")
	}
	frame := m.View()
	m.Update(transitionTick{effect: old})
	if m.transition != current || m.View() != frame {
		t.Fatal("an old tick affected the subsequent animation")
	}
	for _, key := range []rune{'n', 'r'} {
		if key == 'r' {
			m.Update(checkTick{})
			current = m.transition
		}
		press(m, key)
		frame = m.View()
		m.Update(transitionTick{effect: current})
		if m.transition != nil || m.View() != frame {
			t.Fatalf("an animation survived manual %c", key)
		}
	}
}

func TestFinalPassTransitionInShortTerminal(t *testing.T) {
	m, b := newTestModel(t, "zh", 1)
	m.Update(checkTick{})
	if m.transition == nil || m.state.Index != 0 || b.opens != 0 || !m.state.Done[0] {
		t.Fatal("course completion did not celebrate the final lesson in place")
	}
	for _, size := range [][2]int{{38, 9}, {24, 6}} {
		lines := renderAtSize(t, m, size[0], size[1])
		if !strings.Contains(lines[0], m.lang.T("ui.pass.complete")) {
			t.Fatalf("missing completion banner at width %d: %q", size[0], lines[0])
		}
		m.Update(transitionTick{effect: m.transition})
		if strings.Contains(m.View(), "\x1b") {
			t.Fatal("monochrome transition contains ANSI styling")
		}
	}
	press(m, 'L')
	lines := renderAtSize(t, m, 160, 24)
	if !strings.Contains(lines[0], m.lang.T("ui.pass.complete")) {
		t.Fatalf("missing English completion feedback:\n%s", m.View())
	}
}
