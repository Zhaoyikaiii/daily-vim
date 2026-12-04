package training

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".write-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (s *Session) path(index int) string {
	n := fmt.Sprintf("%03d", index+1)
	return filepath.Join(s.root, n, "lesson_"+n+".go")
}

// prepare preserves any existing draft, including an intentionally empty one.
func (s *Session) prepare(index int) error {
	path := s.path(index)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return writeAtomic(path, []byte(s.lessons[index].Start))
}
