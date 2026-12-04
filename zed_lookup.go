package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func resolveZedCLI(binary string) (string, error) {
	path, err := exec.LookPath(binary)
	if runtime.GOOS != "windows" || !errors.Is(err, exec.ErrNotFound) ||
		(!strings.EqualFold(binary, "zed") && !strings.EqualFold(binary, "zed.exe")) {
		return path, err
	}

	// A terminal opened before Zed was installed may still have the old PATH.
	// Select the bundled CLI in bin, not the GUI executable one level above it.
	for _, location := range []struct{ env, subdir string }{
		{"LOCALAPPDATA", "Programs"},
		{"ProgramFiles", ""},
		{"ProgramFiles(x86)", ""},
	} {
		root := os.Getenv(location.env)
		if !filepath.IsAbs(root) {
			continue
		}
		cli := filepath.Join(root, location.subdir, "Zed", "bin", "Zed.exe")
		if path, err := exec.LookPath(cli); err == nil {
			return path, nil
		}
	}
	return "", err
}
