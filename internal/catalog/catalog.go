package catalog

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
)

//go:embed data/*/*.json
var resources embed.FS

// Lesson includes an initial cursor position, measured in 1-based characters.
type Lesson struct {
	Title, Topic, Task   string
	Practice, Hint, Keys string
	Start, Goal          string
	Line, Column         int
}

type exercise struct {
	ID, Line, Column  int
	Keys, Start, Goal string
}

type description struct {
	ID                                 int
	Title, Topic, Task, Practice, Hint string
}

func readGroup[T any](name string) ([]T, error) {
	data, err := resources.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var items []T
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return items, nil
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
	return lessons, nil
}

func loadGroup(name, locale string, firstID int) ([]Lesson, error) {
	cases, err := readGroup[exercise](name)
	if err != nil {
		return nil, err
	}
	texts, err := readGroup[description](path.Join("data", locale, path.Base(name)))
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
