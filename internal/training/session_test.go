package training

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
)

func TestWholeCourse(t *testing.T) {
	root := t.TempDir()
	lessons, lang := fixture(t)
	var opened string
	count := 0
	open := func(path string, line, col int, _ i18n.Bundle) error {
		if line != lessons[count].Line || col != lessons[count].Column {
			t.Fatalf("exercise %d: wrong cursor %d:%d", count+1, line, col)
		}
		opened = path
		count++
		return nil
	}
	s, err := New(root, lessons, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	for i, lesson := range lessons {
		start, err := os.ReadFile(opened)
		if err != nil || string(start) != lesson.Start || s.State().Index != i {
			t.Fatalf("exercise %d: incorrect file or active position: %v", i+1, err)
		}
		if pass, _, err := s.Check(); pass || err != nil {
			t.Fatalf("exercise %d: unedited file passed or failed to read: %v", i+1, err)
		}
		write(t, opened, strings.ReplaceAll(strings.TrimSuffix(lesson.Goal, "\n"), "\n", "\r\n"))
		pass, finished, err := s.Check()
		if !pass || finished != (i == len(lessons)-1) || err != nil {
			t.Fatalf("exercise %d: pass=%v finished=%v err=%v", i+1, pass, finished, err)
		}
	}
	if pass, finished, err := s.Check(); pass || !finished || err != nil || count != len(lessons) {
		t.Fatal("course completion reopened a lesson or produced a second pass", err)
	}
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSwitchResumeRetryAndReset(t *testing.T) {
	root := t.TempDir()
	all, lang := fixture(t)
	lessons := all[:3]
	open := func(string, int, int, i18n.Bundle) error { return nil }
	s, err := New(root, lessons, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := New(root, lessons, open, lang); err == nil {
		other.Close()
		t.Fatal("second trainer acquired the same workspace")
	}
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), "partial\n")
	if pass, _, err := s.Check(); pass || err != nil || s.Feedback() == "" {
		t.Fatal("missing feedback for incomplete save", err)
	}
	if err := s.Open(2); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(2), lessons[2].Goal)
	s.openFile = func(string, int, int, i18n.Bundle) error { return errors.New("editor closed") }
	if pass, finished, err := s.Check(); !pass || finished || err == nil {
		t.Fatal("editor failure lost the pass or was not reported")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = New(root, lessons, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !s.state.Done[2] || s.state.Index != 0 {
		t.Fatalf("wrong restored progress: %+v", s.state)
	}
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	draft, err := os.ReadFile(s.path(0))
	if err != nil || string(draft) != "partial\n" {
		t.Fatal("draft was lost", err)
	}
	if err := s.Open(2); err != nil {
		t.Fatal(err)
	}
	if pass, _, err := s.Check(); pass || err != nil {
		t.Fatal("reviewing a completed exercise advanced again", err)
	}
	if err := s.Reset(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.path(2))
	if err != nil || string(data) != lessons[2].Start || s.state.Done[2] {
		t.Fatal("reset did not restore exercise", err)
	}
}

func TestInvalidProgressPreserved(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "progress.json")
	write(t, path, "{")
	lessons, lang := fixture(t)
	if s, err := New(root, lessons, nil, lang); err == nil {
		s.Close()
		t.Fatal("corrupt progress was accepted")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "{" {
		t.Fatal("corrupt progress was overwritten", err)
	}
}

func TestCheckIgnoresInactiveLesson(t *testing.T) {
	lessons, lang := fixture(t)
	s, err := New(t.TempDir(), lessons, func(string, int, int, i18n.Bundle) error { return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	if err := s.Open(1); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), lessons[0].Goal)
	if pass, _, err := s.Check(); pass || err != nil || s.state.Done[0] || s.state.Index != 1 {
		t.Fatal("a save to an inactive lesson affected progress", err)
	}
}

func fixture(t *testing.T) ([]catalog.Lesson, i18n.Bundle) {
	t.Helper()
	lang, err := i18n.Load(i18n.Default)
	if err != nil {
		t.Fatal(err)
	}
	lessons, err := catalog.Load(lang.Locale)
	if err != nil {
		t.Fatal(err)
	}
	return lessons, lang
}
