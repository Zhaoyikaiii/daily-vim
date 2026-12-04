package training

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
)

func newLanguageSession(t *testing.T, root string, open OpenFile) *Session {
	t.Helper()
	lessons, lang := fixture(t)
	s, err := New(root, lessons, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestLanguagePreferenceOnRestart(t *testing.T) {
	root := t.TempDir()
	// The initial bundle is always English, including when overriding a saved
	// Chinese preference with an explicit English startup argument.
	for _, run := range []struct{ request, locale string }{
		{"", "en"}, {"zh-CN", "zh"}, {"", "zh"}, {"en", "en"}, {"", "en"},
	} {
		s := newLanguageSession(t, root, nil)
		if err := s.ConfigureLanguage(run.request); err != nil {
			t.Fatal(err)
		}
		if s.Language().Locale != run.locale {
			t.Fatalf("requested %q, expected %q, got %q", run.request, run.locale, s.Language().Locale)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLanguageSwitchPreservesDraftAndLocalizesFeedback(t *testing.T) {
	var opened []string
	open := func(_ string, _, _ int, lang i18n.Bundle) error {
		opened = append(opened, lang.Locale)
		if lang.Locale == "zh" {
			return errors.New(lang.T("zed.timeout"))
		}
		return nil
	}
	s := newLanguageSession(t, t.TempDir(), open)
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), s.Lessons()[0].Goal)
	if passed, _, err := s.Check(); !passed || err != nil {
		t.Fatal("first lesson did not pass", err)
	}
	path := s.path(1)
	draft := "package practice\n\nconst status = \"busy\"\n"
	write(t, path, draft)
	stamp := time.Unix(3600, 0)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if pass, _, err := s.Check(); pass || err != nil || s.Feedback() != s.lang.T("check.difference", 3) {
		t.Fatal("missing initial feedback", err)
	}
	before := s.State()
	if err := s.SetLanguage("zh"); err != nil {
		t.Fatal(err)
	}
	zh, err := catalog.Load("zh")
	if err != nil {
		t.Fatal(err)
	}
	after := s.State()
	if before.Index != after.Index || !slices.Equal(before.Done, after.Done) || !reflect.DeepEqual(s.Lessons()[1], zh[1]) {
		t.Fatal("the language switch changed progress or left the exercise in English")
	}
	if s.Feedback() != s.lang.T("check.difference", 3) || !slices.Equal(opened, []string{"en", "en"}) {
		t.Fatal("the language switch left stale feedback or reopened Zed")
	}
	info, err := os.Stat(path)
	if err != nil || !info.ModTime().Equal(stamp) {
		t.Fatal("switch rewrote the draft", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != draft {
		t.Fatal("switch changed draft text", err)
	}
	if err := s.Open(1); err == nil || err.Error() != s.Language().T("zed.timeout") {
		t.Fatal("opening Zed used the wrong language", err)
	}
}

func TestLanguageSaveFailureKeepsDisplayedCourse(t *testing.T) {
	root := t.TempDir()
	s := newLanguageSession(t, root, nil)
	db, err := sql.Open("sqlite", filepath.Join(root, databaseName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TRIGGER reject_switch BEFORE UPDATE OF locale ON sessions
		BEGIN SELECT RAISE(ABORT, 'test write failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	original := s.Lessons()[0]
	if err := s.SetLanguage("zh"); err == nil || s.Language().Locale != "en" || !reflect.DeepEqual(s.Lessons()[0], original) {
		t.Fatal("failed preference write changed the active language or course", err)
	}
}
