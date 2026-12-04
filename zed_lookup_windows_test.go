package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveZedCLIWindows(t *testing.T) {
	root := t.TempDir()
	local := filepath.Join(root, "Local AppData")
	machine := filepath.Join(root, "Program Files")
	bin := filepath.Join(root, "bin")
	empty := filepath.Join(root, "empty")
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("ProgramFiles", machine)
	t.Setenv("ProgramFiles(x86)", empty)
	t.Setenv("PATH", empty)
	t.Setenv("PATHEXT", ".EXE")
	t.Setenv("NoDefaultCurrentDirectoryInExePath", "1")

	localCLI := fakeCLI(t, local, "Programs", "Zed", "bin", "Zed.exe")
	machineCLI := fakeCLI(t, machine, "Zed", "bin", "Zed.exe")
	pathCLI := fakeCLI(t, bin, "zed.exe")
	customCLI := fakeCLI(t, bin, "my-editor.exe")

	t.Run("per-user install outside PATH", func(t *testing.T) {
		t.Setenv("ProgramFiles", empty)
		checkCLI(t, "zed", localCLI)
	})
	t.Run("machine install outside PATH", func(t *testing.T) {
		t.Setenv("LOCALAPPDATA", empty)
		checkCLI(t, "zed", machineCLI)
	})
	t.Run("PATH takes precedence", func(t *testing.T) {
		t.Setenv("PATH", bin)
		checkCLI(t, "zed", pathCLI)
	})
	t.Run("custom name on PATH", func(t *testing.T) {
		t.Setenv("PATH", bin)
		checkCLI(t, "my-editor", customCLI)
	})
	t.Run("explicit path outside PATH", func(t *testing.T) {
		checkCLI(t, customCLI, customCLI)
	})
	t.Run("missing overrides stay missing", func(t *testing.T) {
		for _, binary := range []string{"my-editor", filepath.Join(empty, "zed.exe")} {
			if got, err := resolveZedCLI(binary); err == nil {
				t.Errorf("resolveZedCLI(%q) = %q, want a lookup error", binary, got)
			}
		}
	})
}

func fakeCLI(t *testing.T, parts ...string) string {
	t.Helper()
	path := filepath.Join(parts...)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkCLI(t *testing.T, request, want string) {
	t.Helper()
	got, err := resolveZedCLI(request)
	if err != nil || !strings.EqualFold(filepath.Clean(got), want) {
		t.Errorf("resolveZedCLI(%q) = %q, %v; want %q", request, got, err, want)
	}
}
