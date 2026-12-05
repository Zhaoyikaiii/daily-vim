package catalog

import (
	"strings"
	"testing"
)

func validExtension() Extension {
	text := LessonText{Title: "Uppercase a word", Topic: "g commands", Task: "Change ready to READY.", Technique: "Use gUiw.", Hint: "The cursor is inside ready."}
	return Extension{Key: "uppercase-word", Start: "package practice\n\nconst mode = \"ready\"\n", Goal: "package practice\n\nconst mode = \"READY\"\n", Line: 3, Column: 15, Keys: "gUiw", EN: text, ZH: text}
}

func TestExtensionValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Extension)
	}{
		{"key path", func(e *Extension) { e.Key = "../outside" }},
		{"missing translation", func(e *Extension) { e.ZH.Hint = "" }},
		{"terminal control", func(e *Extension) { e.EN.Title = "\x1b[2J" }},
		{"invalid UTF8", func(e *Extension) { e.Start += string([]byte{0xff}) }},
		{"large buffer", func(e *Extension) { e.Start += strings.Repeat("x", 65536) }},
		{"invalid target", func(e *Extension) { e.Goal = "package practice\nfunc (" }},
		{"identical target", func(e *Extension) { e.Goal = strings.ReplaceAll(e.Start, "\n", "\r\n") }},
		{"cursor line", func(e *Extension) { e.Line = 4 }},
		{"cursor column", func(e *Extension) { e.Column = 0 }},
		{"missing keys", func(e *Extension) { e.Keys = "" }},
		{"invalid key check", func(e *Extension) { e.KeyChecks = []KeyCheck{{Key: "/"}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := validExtension()
			tc.edit(&e)
			if err := e.Validate(); err == nil {
				t.Fatal("accepted invalid exercise")
			}
		})
	}
	e := validExtension()
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	e.Start = "package practice\n// café\n"
	e.Line, e.Column = 2, 7
	if err := e.Validate(); err != nil {
		t.Fatal("cursor on Unicode character was rejected", err)
	}
	e.Column++
	if err := e.Validate(); err == nil {
		t.Fatal("a byte offset past the last character was accepted as a cursor")
	}
	// Starter code may intentionally contain a syntax error to repair.
	e.Start = "package practice\nfunc broken(\n"
	e.Column = 1
	if err := e.Validate(); err != nil {
		t.Fatal("invalid starter syntax must remain usable as an editing task", err)
	}
}
