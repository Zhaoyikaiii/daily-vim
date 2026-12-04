package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/store"
	"daily-vim/internal/training"
)

func TestAdjacentKeysOpenLessonsAndPreserveDraft(t *testing.T) {
	root := t.TempDir()
	lessons, err := catalog.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	m, _ := newTestModel(t, "en", len(lessons))
	var opened string
	s, err := training.New(root, lessons, func(path string, _, _ int, _ i18n.Bundle) error {
		opened = path
		return nil
	}, m.lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	m.backend, m.lessons, m.state = s, lessons, s.State()
	if err := os.WriteFile(opened, []byte(lessons[0].Goal), 0600); err != nil {
		t.Fatal(err)
	}
	m.Update(checkTick{})
	if m.state.Index != 1 || !m.state.Done[0] {
		t.Fatal("first lesson did not pass")
	}
	const draft = "package practice\n// my unfinished edit\n"
	if err := os.WriteFile(opened, []byte(draft), 0600); err != nil {
		t.Fatal(err)
	}

	// The digits highlight a different row in the catalog. Both shortcuts
	// should still move relative to the editor's currently open lesson.
	for _, step := range []struct {
		keys string
		want int
	}{{"N", 1}, {"N", len(lessons)}, {"5n", 1}, {"4N", len(lessons)}, {"n", 1}, {"n", 2}} {
		for _, key := range step.keys {
			press(m, key)
		}
		file := fmt.Sprintf("lesson_%03d.go", step.want)
		if m.state.Index+1 != step.want || m.browsing || filepath.Base(opened) != file {
			t.Fatalf("%q: wanted lesson %d in practice, got %d, browsing=%t, file=%s", step.keys, step.want, m.state.Index+1, m.browsing, opened)
		}
	}
	if data, err := os.ReadFile(opened); err != nil || string(data) != draft {
		t.Fatalf("revisiting the unfinished lesson lost its draft: %q (%v)", data, err)
	}
	press(m, 'n')
	db, err := store.Open(filepath.Join(root, "progress.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	current, done, exists, err := db.Load()
	if err != nil || !exists || current != 3 || !slices.Equal(done, []int{1}) {
		t.Fatalf("saved lesson %d, passed %v, exists=%t, error=%v", current, done, exists, err)
	}
}
