package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestZedCLIFallbacksDarwin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	want := []string{
		"/Applications/Zed.app/Contents/MacOS/cli",
		filepath.Join(home, "Applications", "Zed.app", "Contents", "MacOS", "cli"),
	}
	if got := zedCLIFallbacks(); !slices.Equal(got, want) {
		t.Fatalf("zedCLIFallbacks() = %q, want %q", got, want)
	}
}

func TestResolveZedCLIDarwin(t *testing.T) {
	root := t.TempDir()
	writeCLI := func(parts ...string) string {
		t.Helper()
		path := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	systemCLI := writeCLI("Applications", "Zed.app", "Contents", "MacOS", "cli")
	userCLI := writeCLI("User Applications", "Zed.app", "Contents", "MacOS", "cli")
	pathCLI := writeCLI("bin", "zed")
	customCLI := writeCLI("bin", "my-editor")
	missingCLI := filepath.Join(root, "missing", "cli")
	nonExecutableCLI := writeCLI("non-executable", "cli")
	if err := os.Chmod(nonExecutableCLI, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(root, "empty"))

	for _, tc := range []struct {
		name       string
		binary     string
		path       string
		candidates []string
		want       string
	}{
		{"system install outside PATH", "zed", "", []string{systemCLI, userCLI}, systemCLI},
		{"user install outside PATH", "zed", "", []string{missingCLI, userCLI}, userCLI},
		{"skip non-executable CLI", "zed", "", []string{nonExecutableCLI, userCLI}, userCLI},
		{"PATH takes precedence", "zed", filepath.Dir(pathCLI), []string{systemCLI}, pathCLI},
		{"custom name on PATH", "my-editor", filepath.Dir(customCLI), []string{systemCLI}, customCLI},
		{"explicit path outside PATH", customCLI, "", []string{systemCLI}, customCLI},
		{"missing custom command", "my-editor", "", []string{systemCLI}, ""},
		{"missing explicit path", missingCLI, "", []string{systemCLI}, ""},
		{"missing CLI", "zed", "", []string{missingCLI}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.path != "" {
				t.Setenv("PATH", tc.path)
			}
			got, err := resolveZedCLIWithFallbacks(tc.binary, tc.candidates)
			if tc.want == "" {
				if !errors.Is(err, exec.ErrNotFound) && !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("resolveZedCLIWithFallbacks(%q) = %q, %v; want not found", tc.binary, got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("resolveZedCLIWithFallbacks(%q) = %q, %v; want %q", tc.binary, got, err, tc.want)
			}
		})
	}
}
