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
	return resolveZedCLIWithFallbacks(binary, zedCLIFallbacks())
}

func resolveZedCLIWithFallbacks(binary string, candidates []string) (string, error) {
	path, err := exec.LookPath(binary)
	defaultCLI := binary == "zed"
	if runtime.GOOS == "windows" {
		defaultCLI = strings.EqualFold(binary, "zed") || strings.EqualFold(binary, "zed.exe")
	}
	if !errors.Is(err, exec.ErrNotFound) || !defaultCLI {
		return path, err
	}

	for _, cli := range candidates {
		if path, err := exec.LookPath(cli); err == nil {
			return path, nil
		}
	}
	return "", err
}

func zedCLIFallbacks() []string {
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		// macOS bundles the CLI separately from the GUI, even when the
		// optional zed symlink has not been installed on PATH.
		candidates = append(candidates, "/Applications/Zed.app/Contents/MacOS/cli")
		if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
			candidates = append(candidates, filepath.Join(home, "Applications", "Zed.app", "Contents", "MacOS", "cli"))
		}
	case "windows":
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
			candidates = append(candidates, filepath.Join(root, location.subdir, "Zed", "bin", "Zed.exe"))
		}
	}
	return candidates
}
