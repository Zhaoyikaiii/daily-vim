package recording

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"time"
)

var attemptID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

type Store struct{ root string }

func NewStore(drafts string) *Store { return &Store{root: filepath.Join(drafts, "recordings")} }

func (s *Store) dir(id string) (string, error) {
	if !attemptID.MatchString(id) {
		return "", errors.New("invalid attempt_id")
	}
	return filepath.Join(s.root, id), nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".recording-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(append(data, '\n'))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (s *Store) save(attempt Attempt) error {
	dir, err := s.dir(attempt.ID)
	if err != nil {
		return err
	}
	return writeJSON(filepath.Join(dir, "attempt.json"), attempt)
}

func (s *Store) load(id string) (Attempt, error) {
	dir, err := s.dir(id)
	if err != nil {
		return Attempt{}, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "attempt.json"))
	if err != nil {
		return Attempt{}, err
	}
	var attempt Attempt
	if err := json.Unmarshal(data, &attempt); err != nil {
		return Attempt{}, err
	}
	if attempt.Version != 1 || attempt.ID != id {
		return Attempt{}, errors.New("recording metadata does not match its directory or schema version")
	}
	return attempt, nil
}

func (s *Store) List(input ListInput) (ListResult, error) {
	if input.LessonID < 0 || input.Limit < 0 || input.Limit > 100 {
		return ListResult{}, errors.New("lesson_id must be positive and limit must be between 1 and 100")
	}
	limit := input.Limit
	if limit == 0 {
		limit = 20
	}
	result := ListResult{Attempts: []Summary{}}
	dirs, err := os.ReadDir(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	for _, dir := range dirs {
		if !dir.IsDir() || !attemptID.MatchString(dir.Name()) {
			continue
		}
		attempt, err := s.load(dir.Name())
		if errors.Is(err, os.ErrNotExist) {
			// 创建目录和发布第一份原子元数据之间，读取者可能看到尚未准备好的目录。
			continue
		}
		if err != nil {
			return result, err
		}
		if input.LessonID == 0 || input.LessonID == attempt.LessonID {
			result.Attempts = append(result.Attempts, Summary{attempt.ID, attempt.LessonID, attempt.Title, attempt.Phase, attempt.CreatedMS, attempt.EndReason})
		}
	}
	sort.Slice(result.Attempts, func(i, j int) bool { return result.Attempts[i].CreatedMS > result.Attempts[j].CreatedMS })
	result.Attempts = result.Attempts[:min(len(result.Attempts), limit)]
	return result, nil
}

func (s *Store) events(id string) ([]Event, bool, error) {
	dir, err := s.dir(id)
	if err != nil {
		return nil, false, err
	}
	file, err := os.Open(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		return nil, false, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	events := []Event{}
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return events, len(line) > 0, nil
		}
		if err != nil {
			return nil, false, err
		}
		var event Event
		if err := json.Unmarshal(line, &event); err != nil {
			return nil, false, fmt.Errorf("recording %s: %w", id, err)
		}
		if event.Seq != len(events)+1 || event.TimeMS <= 0 {
			return nil, false, errors.New("recording contains an invalid event sequence or timestamp")
		}
		events = append(events, event)
	}
}

func eligible(event Event, attempt Attempt) bool {
	return attempt.EndedMS == 0 || event.TimeMS <= attempt.EndedMS || event.Kind == "stopped" || event.Kind == "error" || event.Kind == "ready"
}

// The native helper can finish after an abrupt trainer exit. Its final event
// still bounds the trace even when the trainer never finalized attempt.json.
func reconcile(attempt Attempt, events []Event) Attempt {
	for _, event := range events {
		switch event.Kind {
		case "ready":
			if attempt.StartedMS == 0 {
				attempt.StartedMS, attempt.ZedVersion = event.TimeMS, event.ZedVersion
			}
		case "error":
			if attempt.Error == "" {
				attempt.Error = event.Reason
			}
		case "stopped":
			cutoff := event.TimeMS
			if event.CutoffMS > 0 {
				cutoff = event.CutoffMS
			}
			if attempt.EndedMS == 0 || cutoff < attempt.EndedMS {
				attempt.EndedMS = cutoff
			}
			if attempt.Phase != "stopped" && attempt.Phase != "failed" {
				attempt.Phase, attempt.EndReason = "stopped", event.Reason
				attempt.Limitations = slices.Clone(attempt.Limitations)
				attempt.Limitations = append(attempt.Limitations, "metadata_finalization_incomplete")
			}
			if attempt.Error != "" {
				attempt.Phase = "failed"
			}
		}
	}
	return attempt
}

func (s *Store) Trace(input TraceInput) (TraceResult, error) {
	if input.AfterSeq < 0 || input.Limit < 0 || input.Limit > 500 {
		return TraceResult{}, errors.New("after_seq must be nonnegative and limit must be between 1 and 500")
	}
	attempt, err := s.load(input.AttemptID)
	if err != nil {
		return TraceResult{}, err
	}
	events, partial, err := s.events(input.AttemptID)
	if err != nil {
		return TraceResult{}, err
	}
	attempt = reconcile(attempt, events)
	limit := input.Limit
	if limit == 0 {
		limit = 100
	}
	result := TraceResult{AttemptID: input.AttemptID, Events: []Event{}, NextSeq: input.AfterSeq, TrailingPartial: partial}
	for _, event := range events {
		if event.Seq <= input.AfterSeq || !eligible(event, attempt) {
			continue
		}
		if len(result.Events) == limit {
			result.HasMore = true
			break
		}
		result.Events = append(result.Events, event)
		result.NextSeq = event.Seq
	}
	return result, nil
}

func (s *Store) Detail(input AttemptInput) (Detail, error) {
	attempt, err := s.load(input.AttemptID)
	if err != nil {
		return Detail{}, err
	}
	events, partial, err := s.events(input.AttemptID)
	if err != nil {
		return Detail{}, err
	}
	attempt = reconcile(attempt, events)
	return Detail{Attempt: attempt, Metrics: analyze(attempt, events, partial, time.Now().UnixMilli())}, nil
}
