package training

import (
	"errors"
	"slices"
	"strings"
)

// Ignore platform line endings and a single optional terminal newline. Indent,
// blank lines and spaces inside literals and comments are part of the exercise.
func normalized(text string) string {
	return strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

func firstDifference(got, want string) int {
	a, b := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < min(len(a), len(b)); i++ {
		if a[i] != b[i] {
			return i + 1
		}
	}
	return min(len(a), len(b)) + 1
}

func (s *Session) Feedback() string {
	if s.differenceLine == 0 {
		return ""
	}
	return s.lang.T("check.difference", s.differenceLine)
}

func (s *Session) Check() (passed, finished bool, err error) {
	return s.check("")
}

// Submit 在同一次读取中核对内容版本并验题，防止提交读取之后又发生变化的答案。
func (s *Session) Submit(answerSHA256 string) (passed, finished bool, err error) {
	return s.check(answerSHA256)
}

func (s *Session) check(answerSHA256 string) (passed, finished bool, err error) {
	i := s.state.Index
	if s.repeatError != nil {
		return false, false, s.repeatError
	}
	if s.state.Done[i] && !s.state.Fixed && !s.state.Repeating {
		return false, !slices.Contains(s.state.Done, false), nil
	}
	result, err := s.Inspect(i)
	if err != nil {
		return false, false, err
	}
	if answerSHA256 != "" && result.AnswerSHA256 != answerSHA256 {
		return false, false, errors.New("the saved answer changed; inspect it again before submitting")
	}
	if !result.Passed {
		s.differenceLine = 0
		if !result.Unchanged {
			s.differenceLine = result.DifferenceLine
		}
		return false, false, nil
	}

	if s.state.Fixed {
		return s.repeat()
	}
	return s.advance()
}

// A successful fixed-mode attempt keeps its completion mark, then restores the
// same draft and cursor. If restoration fails, do not count the unchanged goal
// as another pass every poll; an explicit reopen/reset/mode toggle retries it.
func (s *Session) repeat() (passed, finished bool, err error) {
	next := s.State()
	next.Done[next.Index] = true
	next.Repeating = false
	if err := s.save(next); err != nil {
		return false, false, err
	}
	if err := writeAtomic(s.path(next.Index), []byte(s.lessons[next.Index].Start)); err != nil {
		s.repeatError = err
		return true, false, err
	}
	s.repeatError = nil
	s.state.Repeating = true
	s.differenceLine = 0
	return true, false, s.focus()
}

func (s *Session) advance() (passed, finished bool, err error) {
	next := s.State()
	next.Repeating = false
	next.Done[next.Index] = true
	finished = !slices.Contains(next.Done, false)
	if !finished {
		// Continue in course order, wrapping around to skipped exercises.
		for next.Done[next.Index] {
			next.Index = (next.Index + 1) % len(next.Done)
		}
		if err := s.prepare(next.Index); err != nil {
			return false, false, err
		}
	}
	if err := s.save(next); err != nil {
		return false, false, err
	}
	s.differenceLine = 0
	if !finished {
		// The pass is durable even if the editor needs to be reopened.
		err = s.focus()
	}
	return true, finished, err
}
