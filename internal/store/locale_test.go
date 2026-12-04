package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestLocaleMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.sqlite")
	legacy, err := sql.Open("sqlite", fileURL(path))
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`
		CREATE TABLE sessions (id INTEGER PRIMARY KEY AUTOINCREMENT, current_lesson INTEGER NOT NULL);
		CREATE TABLE completions (id INTEGER PRIMARY KEY AUTOINCREMENT, completed_at DATETIME NOT NULL);
		INSERT INTO sessions (id, current_lesson) VALUES (1, 3);
		INSERT INTO completions (id, completed_at) VALUES (2, '2025-01-01 00:00:00');
	`)
	closeErr := legacy.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("prepare legacy database: exec=%v, close=%v", err, closeErr)
	}

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	assertState(t, s, 3, []int{2})
	assertLocale(t, s, "en")
}

func TestLocalePersistsAcrossProgressChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.sqlite")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(1, nil); err != nil {
		t.Fatal(err)
	}
	assertLocale(t, s, "en")
	if err := s.SetLocale("zh"); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(2, []int{1}); err != nil {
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
	assertState(t, s, 2, []int{1})
	assertLocale(t, s, "zh")
	if err := s.Save(1, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.SetLocale("unsupported"); err == nil {
		t.Fatal("saved an unsupported locale")
	}
	assertLocale(t, s, "zh")
}

func assertLocale(t *testing.T, s *Store, want string) {
	t.Helper()
	got, err := s.Locale()
	if err != nil || got != want {
		t.Fatalf("Locale() = %q, %v; want %q", got, err, want)
	}
}
