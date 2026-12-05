package ui

import (
	"strings"
	"testing"
)

func TestFixedKeyRepeatsAndCanBeReleased(t *testing.T) {
	m, b := newTestModel(t, "zh", 3)
	press(m, 'f')
	if !m.state.Fixed || b.resets != 0 || !strings.Contains(m.View(), m.lang.T("ui.fixed.label", 1)) {
		t.Fatal("f did not enable visible fixed mode without resetting the draft", m.View())
	}
	for i := 0; i < 3; i++ {
		m.Update(checkTick{})
		if m.state.Index != 0 || !m.state.Done[0] || m.state.Done[1] || m.completed() != 1 || m.transition != nil || !strings.Contains(m.View(), m.lang.T("ui.fixed.repeated", 1)) {
			t.Fatal("fixed pass advanced or stopped checking a completed lesson", m.View())
		}
	}
	if b.checks != 3 {
		t.Fatal("repetitions were not checked", b.checks)
	}
	press(m, 'f')
	if m.state.Fixed {
		t.Fatal("f did not release fixed mode")
	}
	m.Update(checkTick{})
	if m.state.Index != 1 || !m.state.Done[0] || m.transition == nil {
		t.Fatal("automatic advancement did not resume after release", m.View())
	}
}

func TestFixedListSelectionManualNavigationAndNarrowLayout(t *testing.T) {
	for _, locale := range []string{"en", "zh"} {
		t.Run(locale, func(t *testing.T) {
			m, _ := newTestModel(t, locale, 3)
			press(m, 'l')
			press(m, 'j')
			press(m, 'f')
			if m.browsing || m.state.Index != 1 || !m.state.Fixed {
				t.Fatal("f did not start fixed practice on the highlighted case", m.View())
			}
			press(m, 'n')
			if m.state.Index != 2 || !m.state.Fixed {
				t.Fatal("manual navigation did not move fixed practice")
			}
			press(m, 'l')
			press(m, 'k')
			press(m, 'f')
			if m.state.Index != 1 || !m.state.Fixed {
				t.Fatal("moving the pin disabled fixed practice")
			}
			for _, size := range [][2]int{{148, 24}, {38, 9}, {24, 6}, {14, 4}} {
				lines := renderAtSize(t, m, size[0], size[1])
				if !strings.Contains(lines[0], m.lang.T("ui.fixed.label", 2)) {
					t.Fatal("fixed mode is hidden in a short terminal", lines[0])
				}
			}
			press(m, 'l')
			press(m, 'f')
			if m.state.Fixed {
				t.Fatal("f on the pinned list item did not release it")
			}
		})
	}
}

func TestFixedKeyRejectsInvalidLessonNumbers(t *testing.T) {
	m, b := newTestModel(t, "en", 3)
	press(m, '9')
	press(m, 'f')
	if m.state.Fixed || !m.browsing || b.opens != 0 {
		t.Fatal("f opened a different lesson after an invalid numeric selection")
	}
}
