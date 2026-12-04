package store

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
)

func TestResumeAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "进度 #20%.sqlite")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	_, _, exists, err := s.Load()
	if err != nil || exists {
		t.Fatalf("new database: hasState=%v, err=%v", exists, err)
	}
	if err := s.Save(3, []int{2, 1, 1}); err != nil {
		t.Fatal(err)
	}
	first, err := s.client.Completion.Get(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	assertState(t, s, 3, []int{1, 2})
	if err := s.Save(2, []int{1, 3}); err != nil {
		t.Fatal(err)
	}
	assertState(t, s, 2, []int{1, 3})
	retained, err := s.client.Completion.Get(context.Background(), 1)
	if err != nil || first.CompletedAt.IsZero() || !retained.CompletedAt.Equal(first.CompletedAt) {
		t.Fatalf("first completion time changed: first=%v, retained=%v, err=%v", first, retained, err)
	}
}

func TestInvalidSaveRollsBack(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "progress.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Save(3, []int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(4, []int{0, 3}); err == nil {
		t.Fatal("saved an invalid completion")
	}
	assertState(t, s, 3, []int{1, 2})
	if err := s.Save(1, nil); err != nil {
		t.Fatal(err)
	}
	assertState(t, s, 1, nil)
}

func assertState(t *testing.T, s *Store, wantCurrent int, wantDone []int) {
	t.Helper()
	current, done, exists, err := s.Load()
	if err != nil || !exists || current != wantCurrent || !slices.Equal(done, wantDone) {
		t.Fatalf("Load() = %d, %v, %v, %v; want %d, %v", current, done, exists, err, wantCurrent, wantDone)
	}
}
