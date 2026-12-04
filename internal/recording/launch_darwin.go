package recording

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func checkHelper(app string) error {
	if _, err := os.Stat(filepath.Join(app, "Contents", "MacOS", "DailyVimRecorder")); err != nil {
		return fmt.Errorf("run make recorder to install Daily Vim Recorder: %w", err)
	}
	return nil
}

func launchHelper(app, control, log string) (<-chan error, error) {
	cmd := exec.Command("/usr/bin/open", "-g", "-n", "--stderr", log, "-a", app, "--args", "--session", control)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		if err != nil {
			err = fmt.Errorf("recorder launch failed: %w: %s", err, stderr.String())
		}
		done <- err
	}()
	return done, nil
}

func helperAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
