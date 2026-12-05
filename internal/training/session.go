// Package training manages the editable exercise files and saved progress.
package training

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/store"
	"github.com/gofrs/flock"
)

type State struct {
	Index     int
	Done      []bool
	Fixed     bool // Session-only: repeat the current lesson instead of advancing.
	Repeating bool // A fresh retry is active even if this lesson is already complete.
}

type OpenFile func(path string, line, column int, lang i18n.Bundle) error

type Session struct {
	root           string
	lang           i18n.Bundle
	lessons        []catalog.Lesson
	baseCount      int
	extensions     []catalog.Extension
	state          State
	openFile       OpenFile
	lock           *flock.Flock
	store          *store.Store
	differenceLine int
	repeatError    error
}

func New(root string, lessons []catalog.Lesson, openFile OpenFile, lang i18n.Bundle) (*Session, error) {
	if len(lessons) == 0 {
		return nil, errors.New(lang.T("session.empty"))
	}
	lock, err := lockWorkspace(root, lang)
	if err != nil {
		return nil, err
	}
	db, err := store.Open(filepath.Join(root, databaseName))
	if err != nil {
		lock.Close()
		return nil, err
	}
	s := &Session{root: root, lessons: slices.Clone(lessons), baseCount: len(lessons), openFile: openFile, lock: lock, lang: lang, store: db}
	if err := s.loadExtensions(); err != nil {
		s.Close()
		return nil, err
	}
	if err := s.load(); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func lockWorkspace(root string, lang i18n.Bundle) (*flock.Flock, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(root, ".session.lock"))
	ok, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New(lang.T("session.locked"))
	}
	return lock, nil
}

func (s *Session) Close() error              { return errors.Join(s.store.Close(), s.lock.Close()) }
func (s *Session) Lessons() []catalog.Lesson { return s.lessons }
func (s *Session) State() State {
	next := s.state
	next.Done = slices.Clone(next.Done)
	return next
}

// ToggleFixed changes only the session's automatic advancement mode.
func (s *Session) ToggleFixed() {
	s.state.Fixed = !s.state.Fixed
	s.state.Repeating = true
	s.repeatError = nil
}

func (s *Session) focus() error {
	i := s.state.Index
	lesson := s.lessons[i]
	return s.openFile(s.path(i), lesson.Line, lesson.Column, s.lang)
}

func (s *Session) Open(index int) error {
	if index < 0 || index >= len(s.lessons) {
		return errors.New(s.lang.T("session.range"))
	}
	if err := s.prepare(index); err != nil {
		return err
	}
	next := s.State()
	if index != next.Index {
		next.Repeating = false
	}
	next.Index = index
	if err := s.save(next); err != nil {
		return err
	}
	s.differenceLine = 0
	s.repeatError = nil
	return s.focus()
}

func (s *Session) Reset() error {
	i := s.state.Index
	if err := s.prepare(i); err != nil {
		return err
	}
	prev := s.State()
	next := s.State()
	next.Done[i] = false
	next.Repeating = false
	if err := s.save(next); err != nil {
		return err
	}
	if err := writeAtomic(s.path(i), []byte(s.lessons[i].Start)); err != nil {
		return errors.Join(err, s.save(prev))
	}
	s.differenceLine = 0
	s.repeatError = nil
	return s.focus()
}
