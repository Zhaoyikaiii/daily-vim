package training

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"daily-vim/internal/i18n"
)

func TestImportLegacyProgressOnce(t *testing.T) {
	root := t.TempDir()
	lessons, lang := fixture(t)
	path := filepath.Join(root, "progress.json")
	legacy := `{"current":2,"completed":[1]}`
	write(t, path, legacy)

	open := func(string, int, int, i18n.Bundle) error { return nil }
	s, err := New(root, lessons, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	if s.state.Index != 1 || !s.state.Done[0] || s.state.Done[1] {
		t.Fatalf("lost imported progress: %+v", s.state)
	}
	if err := s.Open(2); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != legacy {
		t.Fatal("import modified legacy progress", err)
	}
	db, err := os.ReadFile(filepath.Join(root, databaseName))
	if err != nil || !bytes.HasPrefix(db, []byte("SQLite format 3\x00")) {
		t.Fatal("progress is not in an SQLite database", err)
	}
	s, err = New(root, lessons, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.state.Index != 2 || !s.state.Done[0] {
		t.Fatal("reopening the workspace reimported stale legacy progress")
	}
}

func TestSaveFailureDoesNotAdvanceOrEraseDraft(t *testing.T) {
	lessons, lang := fixture(t)
	focusCount := 0
	s, err := New(t.TempDir(), lessons, func(string, int, int, i18n.Bundle) error { focusCount++; return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), lessons[0].Goal)
	if err := s.store.Close(); err != nil {
		t.Fatal(err)
	}
	if pass, _, err := s.Check(); pass || err == nil || s.state.Index != 0 || focusCount != 1 || s.state.Done[0] {
		t.Fatal("failed database write advanced the lesson or launched Zed")
	}
	if err := s.Reset(); err == nil {
		t.Fatal("reset ignored database write failure")
	}
	data, err := os.ReadFile(s.path(0))
	if err != nil || string(data) != lessons[0].Goal {
		t.Fatal("reset discarded the draft despite failed save", err)
	}
}
