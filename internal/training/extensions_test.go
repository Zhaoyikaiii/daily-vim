package training

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
)

func customLesson(key string) catalog.Extension {
	return catalog.Extension{Key: key, Start: "package practice\n\nconst mode = \"ready\"\n", Goal: "package practice\n\nconst mode = \"READY\"\n", Line: 3, Column: 15, Keys: "gUiw",
		EN: catalog.LessonText{Title: "Uppercase a word", Topic: "g commands", Task: "Change ready to READY.", Technique: "Use gUiw.", Hint: "Start inside ready."},
		ZH: catalog.LessonText{Title: "把整个词转成大写", Topic: "g 命令", Task: "把 ready 改成 READY。", Technique: "用 gUiw 修改整个词。", Hint: "光标在 ready 内。"}}
}

func TestAddedLessonsSurviveRestartLanguageSwitchAndCompletion(t *testing.T) {
	root := t.TempDir()
	lessons, lang := fixture(t)
	base := lessons[:3]
	opens := 0
	open := func(string, int, int, i18n.Bundle) error { opens++; return nil }
	s, err := New(root, base, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), base[0].Goal)
	if passed, _, err := s.Check(); !passed || err != nil {
		t.Fatal("could not complete an original lesson", err)
	}
	write(t, s.path(1), "unfinished draft\n")
	before := s.State()
	openCount := opens
	input := []catalog.Extension{customLesson("first"), customLesson("second")}
	results, err := s.AddLessons(input)
	if err != nil || len(results) != 2 || results[0].LessonID != 4 || results[1].LessonID != 5 || !results[0].Created || !results[1].Created {
		t.Fatal("unexpected addition receipt", results, err)
	}
	if s.state.Index != before.Index || !reflect.DeepEqual(s.state.Done[:3], before.Done) || s.state.Done[3] || s.state.Done[4] || opens != openCount {
		t.Fatal("adding lessons changed existing progress or opened Zed", s.State())
	}
	if data, err := os.ReadFile(s.path(1)); err != nil || string(data) != "unfinished draft\n" {
		t.Fatal("existing draft was changed", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = New(root, base, open, lang)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.lessons) != 5 || len(s.state.Done) != 5 || !s.state.Done[0] || s.state.Index != 1 {
		t.Fatal("restart lost lessons or progress", s.State())
	}
	if err := s.SetLanguage("zh"); err != nil || s.lessons[3].Title != input[0].ZH.Title {
		t.Fatal("custom lesson failed to localize", err)
	}
	results, err = s.AddLessons(input)
	if err != nil || results[0].Created || results[1].Created || results[0].LessonID != 4 || results[0].Title != input[0].ZH.Title || len(s.lessons) != 5 {
		t.Fatal("identical retry appended duplicate lessons", results, err)
	}
	if err := s.Open(3); err != nil {
		t.Fatal(err)
	}
	inspection, err := s.Inspect(3)
	if err != nil || inspection.Answer != input[0].Start || inspection.Passed {
		t.Fatal("new lesson did not open with its starter", inspection, err)
	}
	write(t, s.path(3), input[0].Goal)
	if passed, finished, err := s.Check(); !passed || finished || err != nil || !s.state.Done[3] {
		t.Fatal("custom lesson could not be completed", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = New(root, base, open, lang)
	if err != nil || !s.state.Done[3] {
		t.Fatal("custom lesson completion was lost after restart", err)
	}
	if err := s.ConfigureLanguage(""); err != nil || s.lessons[3].Title != input[0].ZH.Title {
		t.Fatal("saved language preference lost the extended course", err)
	}
}

func TestLessonBatchFailuresAreAtomic(t *testing.T) {
	lessons, lang := fixture(t)
	s, err := New(t.TempDir(), lessons, nil, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	first := customLesson("existing")
	if _, err := s.AddLessons([]catalog.Extension{first}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(s.ExtensionsPath())
	if err != nil {
		t.Fatal(err)
	}
	invalid := customLesson("invalid")
	invalid.Column = 999
	conflict := first
	conflict.Goal = "package different\n"
	for _, batch := range [][]catalog.Extension{
		nil,
		make([]catalog.Extension, 21),
		{customLesson("new"), invalid},
		{customLesson("new"), conflict},
		{customLesson("new"), customLesson("new")},
	} {
		if _, err := s.AddLessons(batch); err == nil {
			t.Fatal("invalid batch was accepted")
		}
		after, err := os.ReadFile(s.ExtensionsPath())
		if err != nil || string(after) != string(before) || len(s.lessons) != len(lessons)+1 || len(s.state.Done) != len(s.lessons) {
			t.Fatal("failed batch partially changed the course", err)
		}
	}
}

func TestLessonCatalogWriteFailureKeepsSession(t *testing.T) {
	lessons, lang := fixture(t)
	s, err := New(t.TempDir(), lessons, nil, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := os.Mkdir(s.ExtensionsPath(), 0700); err != nil {
		t.Fatal(err)
	}
	before := s.State()
	if _, err := s.AddLessons([]catalog.Extension{customLesson("test")}); err == nil || len(s.lessons) != len(lessons) || !reflect.DeepEqual(before, s.State()) {
		t.Fatal("failed write changed the running session", err)
	}
}

func TestCorruptOrMismatchedExtensionCatalogIsPreserved(t *testing.T) {
	lessons, lang := fixture(t)
	for _, data := range []string{"{", `{"version":1,"base_lesson_count":2,"lessons":[]}`} {
		root := t.TempDir()
		path := filepath.Join(root, extensionsName)
		write(t, path, data)
		if s, err := New(root, lessons, nil, lang); err == nil {
			s.Close()
			t.Fatal("invalid extension catalog was accepted")
		}
		if actual, err := os.ReadFile(path); err != nil || string(actual) != data {
			t.Fatal("invalid catalog was overwritten", err)
		}
		// A failed load must release the workspace lock.
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		s, err := New(root, lessons, nil, lang)
		if err != nil {
			t.Fatal("failed load left the workspace locked", err)
		}
		s.Close()
	}
}
