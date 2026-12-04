package catalog

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A fresh editor per sequence keeps registers, searches, and recorded macros
// from one exercise from making a later exercise pass accidentally.
func TestLessonKeyReplay(t *testing.T) {
	nvim, err := exec.LookPath("nvim")
	if err != nil {
		t.Skip("install Neovim to replay lesson keys")
	}
	script, err := filepath.Abs(filepath.Join("testdata", "replay.lua"))
	if err != nil {
		t.Fatal(err)
	}
	lessons, err := Load("en")
	if err != nil || len(lessons) == 0 {
		t.Fatalf("load lessons: got %d lessons, error %v", len(lessons), err)
	}
	verified := 0
	for i, lesson := range lessons {
		t.Run(fmt.Sprintf("%03d", i+1), func(t *testing.T) {
			replay := func(t *testing.T, keys string) {
				replayKeys(t, nvim, script, lesson, keys)
				verified++
			}
			t.Run("reference", func(t *testing.T) { replay(t, lesson.Keys) })
			for j, check := range lesson.KeyChecks {
				if check.Alternative != "" {
					t.Run(fmt.Sprintf("alternative-%d", j+1), func(t *testing.T) {
						replay(t, check.Alternative)
					})
				}
			}
		})
	}
	t.Logf("Verified %d key sequences across %d lessons", verified, len(lessons))
}

func replayKeys(t *testing.T, nvim, script string, lesson Lesson, keys string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "draft.go"), []byte(lesson.Start), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, nvim, "--headless", "-u", "NONE", "-i", "NONE", "-n",
		"-l", script, strconv.Itoa(lesson.Line), strconv.Itoa(lesson.Column), keys)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Neovim replay of %q: %v\n%s", keys, err, output)
	}
	got, err := os.ReadFile(filepath.Join(dir, "actual.go"))
	if err != nil {
		t.Fatal(err)
	}
	lines := func(text string) string {
		return strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	}
	if lines(string(got)) != lines(lesson.Goal) {
		t.Fatalf("%q from %d:%d\n got:\n%s\nwant:\n%s", keys, lesson.Line, lesson.Column, got, lesson.Goal)
	}
}
