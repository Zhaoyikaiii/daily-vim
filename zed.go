package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"daily-vim/internal/i18n"
	"daily-vim/internal/training"
)

// Establish one project root before opening a file. Include that root when
// selecting each tab: an ignored draft alone cannot identify its workspace.
func zedOpener(binary, project string, lang i18n.Bundle) training.OpenFile {
	projectReady := false
	return func(path string, line, column int) error {
		cli, err := resolveZedCLI(binary)
		if err != nil {
			if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
				return errors.New(lang.T("zed.missing", binary))
			}
			return errors.New(lang.T("zed.failed", err))
		}
		if !projectReady {
			if err := runZed(cli, lang, project); err != nil {
				return err
			}
			projectReady = true
		}
		target := fmt.Sprintf("%s:%d:%d", path, line, column)
		return runZed(cli, lang, "--add", project, target)
	}
}

func runZed(binary string, lang i18n.Bundle, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return errors.New(lang.T("zed.timeout"))
	default:
		return errors.New(lang.T("zed.failed", strings.TrimSpace(err.Error()+" "+stderr.String())))
	}
}
