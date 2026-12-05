package training

import (
	"errors"
	"os"
	"testing"

	"daily-vim/internal/i18n"
)

func TestFixedPracticeRepeatsAndReleasesWithoutLosingProgress(t *testing.T) {
	all, lang := fixture(t)
	lessons := all[:3]
	var opened []int
	s, err := New(t.TempDir(), lessons, func(_ string, line, col int, _ i18n.Bundle) error {
		opened = append(opened, line*1000+col)
		return nil
	}, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(1); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(1), "unfinished next lesson\n")
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	s.ToggleFixed()
	for round := 0; round < 3; round++ {
		write(t, s.path(0), lessons[0].Goal)
		if passed, finished, err := s.Check(); !passed || finished || err != nil {
			t.Fatalf("round %d: passed=%t finished=%t err=%v", round, passed, finished, err)
		}
		state := s.State()
		if state.Index != 0 || !state.Fixed || !state.Repeating || !state.Done[0] || state.Done[1] {
			t.Fatal("fixed practice moved or erased completion", state)
		}
		data, err := os.ReadFile(s.path(0))
		if err != nil || string(data) != lessons[0].Start || opened[len(opened)-1] != lessons[0].Line*1000+lessons[0].Column {
			t.Fatal("repeat did not restore the starter and cursor", err)
		}
		count := len(opened)
		if passed, finished, err := s.Check(); passed || finished || err != nil || len(opened) != count {
			t.Fatal("unchanged starter triggered another repetition", err)
		}
	}
	write(t, s.path(0), "partial attempt\n")
	if passed, _, err := s.Check(); passed || err != nil || s.Feedback() == "" {
		t.Fatal("incorrect attempt was reset or accepted", err)
	}
	data, err := os.ReadFile(s.path(0))
	if err != nil || string(data) != "partial attempt\n" {
		t.Fatal("incorrect attempt was overwritten", err)
	}
	s.ToggleFixed()
	write(t, s.path(0), lessons[0].Goal)
	if passed, finished, err := s.Check(); !passed || finished || err != nil || s.state.Index != 1 || s.state.Fixed || s.state.Repeating || !s.state.Done[0] {
		t.Fatal("releasing a completed retry did not resume advancement", s.State(), err)
	}
	data, err = os.ReadFile(s.path(1))
	if err != nil || string(data) != "unfinished next lesson\n" {
		t.Fatal("fixed practice touched the next lesson's draft", err)
	}
}

func TestFixedPracticeSurvivesCompletedCourseAndLanguageSwitch(t *testing.T) {
	all, lang := fixture(t)
	root := t.TempDir()
	open := func(string, int, int, i18n.Bundle) error { return nil }
	s, err := New(root, all[:1], open, lang)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), all[0].Goal)
	if passed, finished, err := s.Check(); !passed || !finished || err != nil {
		t.Fatal("initial completion failed", err)
	}
	s.ToggleFixed()
	if err := s.SetLanguage("zh"); err != nil {
		t.Fatal(err)
	}
	if passed, finished, err := s.Check(); !passed || finished || err != nil || !s.state.Fixed || !s.state.Done[0] {
		t.Fatal("completed lesson could not be repeated in place", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = New(root, all[:1], open, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.state.Fixed || s.state.Repeating || !s.state.Done[0] {
		t.Fatal("restart lost completion or retained session-only fixed mode", s.State())
	}
}

func TestFixedPracticeFailureKeepsThePassAndDoesNotLoop(t *testing.T) {
	for _, failure := range []string{"restore", "focus"} {
		t.Run(failure, func(t *testing.T) {
			all, lang := fixture(t)
			opens := 0
			s, err := New(t.TempDir(), all[:2], func(string, int, int, i18n.Bundle) error { opens++; return nil }, lang)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.Open(0); err != nil {
				t.Fatal(err)
			}
			s.ToggleFixed()
			write(t, s.path(0), all[0].Goal)
			if failure == "restore" {
				// Simulate failure after answer validation without permission
				// assumptions that differ between root and ordinary test users.
				if err := os.Remove(s.path(0)); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(s.path(0), 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				s.openFile = func(string, int, int, i18n.Bundle) error { return errors.New("cannot focus Zed") }
			}
			if passed, finished, err := s.repeat(); !passed || finished || err == nil || !s.state.Done[0] || s.state.Index != 0 {
				t.Fatal("failed restart lost the durable pass", err)
			}
			if passed, _, err := s.Check(); passed || (failure == "restore") != (err != nil) || opens != 1 {
				t.Fatal("failed restart was counted again on the next poll", err)
			}
			if failure == "restore" {
				if err := os.Remove(s.path(0)); err != nil {
					t.Fatal(err)
				}
				write(t, s.path(0), all[0].Goal)
				if err := s.Open(0); err != nil {
					t.Fatal(err)
				}
				if passed, _, err := s.Check(); !passed || err != nil {
					t.Fatal("explicit reopen did not unblock retry", err)
				}
			}
		})
	}
}

func TestFixedPracticeSaveFailurePreservesTheCorrectDraft(t *testing.T) {
	all, lang := fixture(t)
	s, err := New(t.TempDir(), all[:2], func(string, int, int, i18n.Bundle) error { return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	s.ToggleFixed()
	write(t, s.path(0), all[0].Goal)
	if err := s.store.Close(); err != nil {
		t.Fatal(err)
	}
	if passed, _, err := s.Check(); passed || err == nil || s.state.Done[0] {
		t.Fatal("failed progress write reset or completed the attempt", err)
	}
	data, err := os.ReadFile(s.path(0))
	if err != nil || string(data) != all[0].Goal {
		t.Fatal("correct draft was erased before progress was saved", err)
	}
}
