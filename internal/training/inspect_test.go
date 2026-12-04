package training

import (
	"os"
	"slices"
	"strings"
	"testing"

	"daily-vim/internal/i18n"
)

func TestInspectSavedAnswerWithoutChangingProgress(t *testing.T) {
	lessons, lang := fixture(t)
	for _, tc := range []struct {
		name       string
		answer     string
		passed     bool
		unchanged  bool
		difference int
	}{
		{"起始内容", lessons[0].Start, false, true, 3},
		{"正确答案", lessons[0].Goal, true, false, 0},
		{"兼容换行", strings.ReplaceAll(strings.TrimSuffix(lessons[0].Goal, "\n"), "\n", "\r\n"), true, false, 0},
		{"未完成的编辑", "package practice\n", false, false, 2},
		{"空文件", "", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(t.TempDir(), lessons[:2], func(string, int, int, i18n.Bundle) error { return nil }, lang)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.Open(0); err != nil {
				t.Fatal(err)
			}
			write(t, s.path(0), tc.answer)
			before := s.State()
			got, err := s.Inspect(0)
			if err != nil || got.Passed != tc.passed || got.Unchanged != tc.unchanged || got.DifferenceLine != tc.difference || got.Answer != tc.answer || len(got.AnswerSHA256) != 64 {
				t.Fatalf("Inspect() = %+v, %v", got, err)
			}
			if after := s.State(); after.Index != before.Index || !slices.Equal(after.Done, before.Done) || s.Feedback() != "" {
				t.Fatalf("只读检查改变了进度或反馈：%+v", after)
			}
			if _, err := s.Inspect(1); !os.IsNotExist(err) {
				t.Fatalf("未打开的题目应报告草稿不存在：%v", err)
			}
		})
	}
}

func TestSubmitRejectsChangedSavedAnswer(t *testing.T) {
	lessons, lang := fixture(t)
	s, err := New(t.TempDir(), lessons[:2], func(string, int, int, i18n.Bundle) error { return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	old, err := s.Inspect(0)
	if err != nil {
		t.Fatal(err)
	}
	write(t, s.path(0), lessons[0].Goal)
	if passed, _, err := s.Submit(old.AnswerSHA256); err == nil || passed || s.State().Done[0] || s.State().Index != 0 {
		t.Fatalf("旧版本提交改变了进度：passed=%t, err=%v", passed, err)
	}
	current, err := s.Inspect(0)
	if err != nil {
		t.Fatal(err)
	}
	if passed, _, err := s.Submit(current.AnswerSHA256); err != nil || !passed || !s.State().Done[0] || s.State().Index != 1 {
		t.Fatalf("当前版本提交失败：passed=%t, err=%v", passed, err)
	}
}
