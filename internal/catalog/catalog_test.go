package catalog

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCourse(t *testing.T) {
	for _, locale := range []string{"en", "zh"} {
		t.Run(locale, func(t *testing.T) { checkCourse(t, locale) })
	}
}

func checkCourse(t *testing.T, locale string) {
	lessons, err := Load(locale)
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) < 100 {
		t.Fatalf("incomplete course: %d exercises", len(lessons))
	}
	titles := map[string]bool{}
	for i, l := range lessons {
		if l.Title == "" || titles[l.Title] || l.Topic == "" || l.Task == "" || l.Hint == "" || l.Keys == "" {
			t.Errorf("exercise %d: incomplete or duplicate lesson", i+1)
		}
		titles[l.Title] = true
		if strings.TrimSpace(l.Practice) == "" {
			t.Errorf("exercise %d: missing %s Vim tip", i+1, locale)
		}
		lines := strings.Split(strings.TrimSuffix(l.Start, "\n"), "\n")
		if l.Line < 1 || l.Line > len(lines) || l.Column < 1 || l.Column > max(1, utf8.RuneCountInString(lines[l.Line-1])) {
			t.Errorf("exercise %d: invalid cursor %d:%d", i+1, l.Line, l.Column)
		}
		if l.Start == l.Goal {
			t.Errorf("exercise %d: identical start and goal", i+1)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "goal.go", l.Goal, parser.AllErrors); err != nil {
			t.Errorf("exercise %d: invalid Go target: %v", i+1, err)
		}
	}
}
