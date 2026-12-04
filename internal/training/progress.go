package training

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const databaseName = "progress.sqlite"

type progress struct {
	Current   int   `json:"current"`
	Completed []int `json:"completed"`
}

func (s *Session) load() error {
	current, done, exists, err := s.store.Load()
	if err != nil {
		return err
	}
	if exists {
		return s.restore(current, done, filepath.Join(s.root, databaseName))
	}
	return s.importLegacy()
}

// An existing SQLite state always wins. Keep the JSON file as a backup.
func (s *Session) importLegacy() error {
	path := filepath.Join(s.root, "progress.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s.save(State{Done: make([]bool, len(s.lessons))})
	}
	if err != nil {
		return err
	}
	var p progress
	if err := json.Unmarshal(data, &p); err != nil {
		return errors.New(s.lang.T("progress.read", path, err))
	}
	if err := s.restore(p.Current, p.Completed, path); err != nil {
		return err
	}
	return s.save(s.state)
}

func (s *Session) restore(current int, completed []int, path string) error {
	if current < 1 || current > len(s.lessons) {
		return errors.New(s.lang.T("progress.invalid", current, path))
	}
	next := State{Index: current - 1, Done: make([]bool, len(s.lessons))}
	for _, n := range completed {
		if n < 1 || n > len(s.lessons) {
			return errors.New(s.lang.T("progress.invalid", n, path))
		}
		next.Done[n-1] = true
	}
	s.state = next
	return nil
}

func (s *Session) save(next State) error {
	var completed []int
	for i, done := range next.Done {
		if done {
			completed = append(completed, i+1)
		}
	}
	if err := s.store.Save(next.Index+1, completed); err != nil {
		return err
	}
	s.state = next
	return nil
}
