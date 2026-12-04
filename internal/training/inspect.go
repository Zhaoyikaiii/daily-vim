package training

import (
	"crypto/sha256"
	"fmt"
	"os"
)

type Inspection struct {
	Path           string `json:"file_path"`
	Answer         string `json:"saved_answer"`
	AnswerSHA256   string `json:"answer_sha256"`
	Passed         bool   `json:"passed"`
	Unchanged      bool   `json:"unchanged"`
	DifferenceLine int    `json:"difference_line,omitempty"`
}

// Inspect 只读取指定题目的已保存内容，不记录通过状态或切题。
func (s *Session) Inspect(index int) (Inspection, error) {
	if index < 0 || index >= len(s.lessons) {
		return Inspection{}, s.lang.Error("session.range")
	}
	path := s.path(index)
	data, err := os.ReadFile(path)
	if err != nil {
		return Inspection{}, err
	}
	lesson := s.lessons[index]
	return InspectContent(path, data, lesson.Start, lesson.Goal), nil
}

// InspectContent 允许录制器对保存时捕获的内容使用同一套验题规则。
func InspectContent(path string, data []byte, start, target string) Inspection {
	got, goal := normalized(string(data)), normalized(target)
	result := Inspection{
		Path: path, Answer: string(data), AnswerSHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
		Passed: got == goal, Unchanged: got == normalized(start),
	}
	if !result.Passed {
		result.DifferenceLine = firstDifference(got, goal)
	}
	return result
}
