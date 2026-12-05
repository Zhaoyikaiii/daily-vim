package catalog

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
)

//go:embed data/*/*.json data/bindings.json
var resources embed.FS

// Lesson includes an initial cursor position, measured in 1-based characters.
type Lesson struct {
	Title, Topic, Task   string
	Practice, Hint, Keys string
	Start, Goal          string
	Line, Column         int
	KeyChecks            []KeyCheck
}

// KeyCheck describes a personal Zed binding that changes this lesson's solution.
// The alternative is a complete sequence from the lesson's starting cursor.
type KeyCheck struct {
	Key         string `json:"key"`
	Action      string `json:"action"`
	Alternative string `json:"alternative,omitempty"`
}

type exercise struct {
	ID, Line, Column  int
	Keys, Start, Goal string
}

type description struct {
	ID                                 int
	Title, Topic, Task, Practice, Hint string
}

func readJSON[T any](name string) (T, error) {
	var value T
	data, err := resources.ReadFile(name)
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

// Load pairs locale-independent Go buffers with descriptions in course order.
func Load(locale string) ([]Lesson, error) {
	groups, err := fs.Glob(resources, "data/cases/*.json")
	if err != nil {
		return nil, err
	}
	var lessons []Lesson
	for _, name := range groups {
		group, err := loadGroup(name, locale, len(lessons)+1)
		if err != nil {
			return nil, err
		}
		lessons = append(lessons, group...)
	}
	bindings, err := readJSON[map[int][]KeyCheck]("data/bindings.json")
	if err != nil {
		return nil, err
	}
	for id, checks := range bindings {
		if id < 1 || id > len(lessons) {
			return nil, fmt.Errorf("data/bindings.json: unknown lesson %d", id)
		}
		lessons[id-1].KeyChecks = checks
	}
	return lessons, nil
}

func loadGroup(name, locale string, firstID int) ([]Lesson, error) {
	cases, err := readJSON[[]exercise](name)
	if err != nil {
		return nil, err
	}
	texts, err := readJSON[[]description](path.Join("data", locale, path.Base(name)))
	if err != nil {
		return nil, err
	}
	if len(cases) != len(texts) {
		return nil, fmt.Errorf("%s: %s resource count mismatch", name, locale)
	}
	lessons := make([]Lesson, len(cases))
	for i, c := range cases {
		t := texts[i]
		if t.ID != c.ID || c.ID != firstID+i {
			return nil, fmt.Errorf("%s: %s ID mismatch at %d", name, locale, firstID+i)
		}
		lessons[i] = Lesson{
			Title: t.Title, Topic: t.Topic, Task: t.Task, Practice: t.Practice, Hint: t.Hint,
			Line: c.Line, Column: c.Column, Start: c.Start, Goal: c.Goal, Keys: c.Keys,
		}
	}
	return lessons, nil
}
