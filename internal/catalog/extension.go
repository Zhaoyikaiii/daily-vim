package catalog

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LessonText supplies the learner-facing description in one language.
type LessonText struct {
	Title     string `json:"title"`
	Topic     string `json:"topic"`
	Task      string `json:"task"`
	Technique string `json:"technique"`
	Hint      string `json:"hint"`
}

// Extension is an append-only, locally authored exercise. Keys are reference
// text, never commands to execute while importing an exercise.
type Extension struct {
	Key       string     `json:"key" jsonschema:"Stable unique slug used for retry deduplication, such as g-uppercase-word-v1. Reuse only for identical content."`
	Start     string     `json:"starter_code" jsonschema:"Initial editable Go buffer, at most 65536 UTF-8 bytes."`
	Goal      string     `json:"target_code" jsonschema:"Expected saved Go buffer. Must parse as Go and differ from starter_code."`
	Line      int        `json:"line" jsonschema:"One-based starting cursor line in starter_code."`
	Column    int        `json:"column" jsonschema:"One-based starting cursor column measured in Unicode characters, not bytes or display cells."`
	Keys      string     `json:"suggested_keys" jsonschema:"Reference Vim sequence from the starting cursor, using notation such as <Esc>. Stored as text; never executed or verified by this tool."`
	EN        LessonText `json:"en" jsonschema:"Complete English description, including technique and hint."`
	ZH        LessonText `json:"zh" jsonschema:"Complete Chinese description, including technique and hint."`
	KeyChecks []KeyCheck `json:"key_checks,omitempty" jsonschema:"Optional known keymap conflicts and alternative reference sequences."`
}

var extensionKey = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,79}$`)

func validText(text string, limit int) bool {
	return strings.TrimSpace(text) != "" && len(text) <= limit && utf8.ValidString(text) &&
		strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' }) == -1
}

// Validate checks importable data without running submitted code or keys.
func (e Extension) Validate() error {
	if !extensionKey.MatchString(e.Key) {
		return errors.New("key must be a 1–80 character lowercase slug containing letters, digits, underscores or hyphens")
	}
	for _, text := range []LessonText{e.EN, e.ZH} {
		for _, field := range []string{text.Title, text.Topic, text.Task, text.Technique, text.Hint} {
			if !validText(field, 4000) {
				return errors.New("en and zh each require title, topic, task, technique and hint (1–4000 UTF-8 bytes, no terminal controls)")
			}
		}
	}
	if !validText(e.Start, 65536) || !validText(e.Goal, 65536) || !validText(e.Keys, 4000) {
		return errors.New("supply nonempty UTF-8 starter_code, target_code (up to 65536 bytes each) and suggested_keys (up to 4000 bytes), without terminal controls")
	}
	normalized := func(text string) string { return strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n") }
	if normalized(e.Start) == normalized(e.Goal) {
		return errors.New("starter_code and target_code must differ beyond line endings")
	}
	lines := strings.Split(normalized(e.Start), "\n")
	if e.Line < 1 || e.Line > len(lines) || e.Column < 1 || e.Column > max(1, utf8.RuneCountInString(lines[e.Line-1])) {
		return errors.New("starting cursor must be inside starter_code (one-based Unicode character coordinates)")
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "target.go", e.Goal, parser.AllErrors); err != nil {
		return fmt.Errorf("target_code is not valid Go syntax: %w", err)
	}
	if len(e.KeyChecks) > 20 {
		return errors.New("at most 20 key_checks are allowed")
	}
	for _, check := range e.KeyChecks {
		if !validText(check.Key, 80) || !validText(check.Action, 200) || check.Alternative != "" && !validText(check.Alternative, 4000) {
			return errors.New("invalid key_checks entry")
		}
	}
	return nil
}

func (e Extension) Lesson(locale string) Lesson {
	text := e.EN
	if locale == "zh" {
		text = e.ZH
	}
	return Lesson{Title: text.Title, Topic: text.Topic, Task: text.Task, Practice: text.Technique, Hint: text.Hint,
		Start: e.Start, Goal: e.Goal, Line: e.Line, Column: e.Column, Keys: e.Keys, KeyChecks: e.KeyChecks}
}
