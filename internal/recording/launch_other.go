//go:build !darwin

package recording

import "errors"

func checkHelper(string) error {
	return errors.New("the independent Zed recorder currently supports macOS")
}

func launchHelper(string, string, string) (<-chan error, error) {
	return nil, errors.New("the independent Zed recorder currently supports macOS")
}

func helperAlive(int) bool { return false }
