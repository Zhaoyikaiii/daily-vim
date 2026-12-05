package training

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"daily-vim/internal/catalog"
)

const extensionsName = "custom-lessons.json"

type extensionFile struct {
	Version   int                 `json:"version"`
	BaseCount int                 `json:"base_lesson_count"`
	Lessons   []catalog.Extension `json:"lessons"`
}

type AddedLesson struct {
	LessonID int    `json:"lesson_id"`
	Key      string `json:"key"`
	Title    string `json:"title"`
	Created  bool   `json:"created"`
}

func (s *Session) ExtensionsPath() string { return filepath.Join(s.root, extensionsName) }

func (s *Session) loadExtensions() error {
	data, err := os.ReadFile(s.ExtensionsPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved extensionFile
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("read %s: %w", extensionsName, err)
	}
	if saved.Version != 1 || saved.BaseCount != s.baseCount {
		return fmt.Errorf("%s does not match this base course; refusing to renumber custom lessons or saved progress", extensionsName)
	}
	seen := map[string]bool{}
	for _, lesson := range saved.Lessons {
		if err := lesson.Validate(); err != nil {
			return fmt.Errorf("%s: %s: %w", extensionsName, lesson.Key, err)
		}
		if seen[lesson.Key] {
			return fmt.Errorf("%s: duplicate key %q", extensionsName, lesson.Key)
		}
		seen[lesson.Key] = true
		if len(lesson.KeyChecks) == 0 {
			lesson.KeyChecks = nil
		}
		s.extensions = append(s.extensions, lesson)
		s.lessons = append(s.lessons, lesson.Lesson(s.lang.Locale))
	}
	return nil
}

// AddLessons validates the whole batch before committing one atomic manifest.
// Existing exercises, drafts, completion marks and the active lesson stay put.
// Stable keys make identical retries safe, including after a trainer restart.
func (s *Session) AddLessons(batch []catalog.Extension) ([]AddedLesson, error) {
	if len(batch) < 1 || len(batch) > 20 {
		return nil, errors.New("supply 1 to 20 lessons per call")
	}
	encoded, err := json.Marshal(batch)
	if err != nil || len(encoded) > 512<<10 {
		return nil, errors.New("lesson batch exceeds 512 KiB")
	}
	next := slices.Clone(s.extensions)
	known := map[string]int{}
	for i, lesson := range next {
		known[lesson.Key] = i
	}
	seen := map[string]bool{}
	results := make([]AddedLesson, 0, len(batch))
	for _, lesson := range batch {
		if err := lesson.Validate(); err != nil {
			return nil, fmt.Errorf("lesson %q: %w", lesson.Key, err)
		}
		if seen[lesson.Key] {
			return nil, fmt.Errorf("duplicate key %q within this batch", lesson.Key)
		}
		seen[lesson.Key] = true
		lesson.KeyChecks = slices.Clone(lesson.KeyChecks)
		if len(lesson.KeyChecks) == 0 {
			lesson.KeyChecks = nil
		}
		index, exists := known[lesson.Key]
		if exists && !reflect.DeepEqual(next[index], lesson) {
			return nil, fmt.Errorf("key %q already belongs to a different lesson; use a new key", lesson.Key)
		}
		if !exists {
			index = len(next)
			next = append(next, lesson)
			known[lesson.Key] = index
		}
		results = append(results, AddedLesson{s.baseCount + index + 1, lesson.Key, lesson.Lesson(s.lang.Locale).Title, !exists})
	}
	if len(next) == len(s.extensions) {
		return results, nil
	}
	data, err := json.MarshalIndent(extensionFile{1, s.baseCount, next}, "", "  ")
	if err != nil {
		return nil, err
	}
	if len(data) > 16<<20 {
		return nil, errors.New("custom lesson catalog exceeds 16 MiB")
	}
	if err := writeAtomic(s.ExtensionsPath(), append(data, '\n')); err != nil {
		return nil, err
	}
	for _, lesson := range next[len(s.extensions):] {
		s.lessons = append(s.lessons, lesson.Lesson(s.lang.Locale))
		s.state.Done = append(s.state.Done, false)
	}
	s.extensions = next
	return results, nil
}
