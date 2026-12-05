package assistant

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
)

func newCoach(t *testing.T) (*Coach, *training.Session) {
	t.Helper()
	lang, err := i18n.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	lessons, err := catalog.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	s, err := training.New(t.TempDir(), lessons[:3], func(string, int, int, i18n.Bundle) error { return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	keymap := zedkeys.Parse([]byte(`[{"context":"VimControl && !menu", "bindings":{"space c c":"editor::ToggleComments", "g t":"terminal_panel::ToggleFocus", "space z":["task::Spawn", {"task_name":"private task argument"}]}}]`))
	return New(s, keymap), s
}

func saveAnswer(t *testing.T, s *training.Session, index int, content string) {
	t.Helper()
	inspection, err := s.Inspect(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inspection.Path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestContextHintsAndProgress(t *testing.T) {
	c, s := newCoach(t)
	context, err := c.GetContext(Target{})
	if err != nil || context.LessonID != 1 || !context.SavedOnly || context.Answer.Answer != s.Lessons()[0].Start || context.StartingCursor.Line != s.Lessons()[0].Line {
		t.Fatalf("练习现场不完整：%+v, %v", context, err)
	}
	encoded, err := json.Marshal(context)
	if err != nil || strings.Contains(string(encoded), "private task argument") {
		t.Fatalf("快捷键上下文包含了动作参数：%s, %v", encoded, err)
	}
	for _, tc := range []struct {
		level   int
		want    string
		wantErr bool
	}{{1, s.Lessons()[0].Practice, false}, {2, s.Lessons()[0].Hint, false}, {3, s.Lessons()[0].Keys, false}, {0, "", true}, {4, "", true}} {
		t.Run(strings.Repeat("提示", max(1, tc.level)), func(t *testing.T) {
			got, err := c.GetHint(HintInput{Target: Target{LessonID: 1}, Level: tc.level})
			if (err != nil) != tc.wantErr || !tc.wantErr && !strings.Contains(got.Text, tc.want) {
				t.Fatalf("GetHint(%d) = %+v, %v", tc.level, got, err)
			}
		})
	}
	context, err = c.GetContext(Target{})
	if err != nil || context.HintLevel != 3 || len(context.SeenHints) != 3 {
		t.Fatal("没有记录已请求的提示", context, err)
	}
	progress := c.Progress()
	if progress.Completed != 0 || progress.Total != 3 || progress.CurrentLessonID != 1 || progress.Topics[0].Total != 3 {
		t.Fatal("进度统计错误", progress)
	}
}

func TestQuestionReplyRemainsAttachedToOriginalSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change string
		stale  bool
	}{
		{"相同答案", "", false},
		{"保存内容变化", "edit", true},
		{"切换题目", "lesson", true},
		{"切换语言", "language", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, s := newCoach(t)
			q, err := c.Ask("为什么这里使用 x？")
			if err != nil {
				t.Fatal(err)
			}
			switch tc.change {
			case "edit":
				saveAnswer(t, s, 0, "package practice\n// edited\n")
			case "lesson":
				if err := s.Open(1); err != nil {
					t.Fatal(err)
				}
			case "language":
				if err := s.SetLanguage("zh"); err != nil {
					t.Fatal(err)
				}
			}
			context, err := c.GetContext(Target{})
			if err != nil || context.RequestID != q.ID || context.LessonID != 1 || context.Answer.Answer != q.Snapshot.Answer.Answer || context.Stale != tc.stale {
				t.Fatalf("问题快照被替换：%+v, %v", context, err)
			}
			input := ReplyInput{c.SessionID, q.ID, context.Revision, "Esc 后按 x 删除光标处的字符。"}
			first, err := c.Reply(input)
			if err != nil || first.Stale != tc.stale || first.Status != "delivered" {
				t.Fatalf("回复未关联到原问题：%+v, %v", first, err)
			}
			second, err := c.Reply(input)
			if err != nil || second != first {
				t.Fatalf("重复回复没有返回相同回执：%+v, %v", second, err)
			}
			input.Text = "另一条回复"
			if _, err := c.Reply(input); err == nil {
				t.Fatal("覆盖了已经发送的回复")
			}
			followup, err := c.Ask("再解释一次")
			if err != nil {
				t.Fatal(err)
			}
			if tc.change != "lesson" && len(followup.Snapshot.History) != 2 {
				t.Fatal("追问缺少此前对话", followup.Snapshot.History)
			}
		})
	}
}

func TestInvalidSelectorsAndReplyVersions(t *testing.T) {
	c, _ := newCoach(t)
	q, err := c.Ask("如何开始？")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		target Target
	}{
		{"其他会话", Target{SessionID: "previous-session"}},
		{"未知问题", Target{RequestID: 200}},
		{"负数题号", Target{LessonID: -1}},
		{"超出题库", Target{LessonID: 100}},
		{"混用题号和问题", Target{LessonID: 1, RequestID: q.ID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.GetContext(tc.target); err == nil {
				t.Fatal("错误选择条件被接受")
			}
		})
	}
	for _, input := range []ReplyInput{
		{c.SessionID, q.ID, "other-revision", "提示"},
		{c.SessionID, 0, q.Snapshot.Revision, "提示"},
		{"", q.ID, q.Snapshot.Revision, "提示"},
		{c.SessionID, q.ID, q.Snapshot.Revision, ""},
	} {
		if _, err := c.Reply(input); err == nil {
			t.Fatalf("无效回复被接受：%+v", input)
		}
	}
}

func TestCheckAndSubmitHaveSeparateEffects(t *testing.T) {
	c, s := newCoach(t)
	old, err := c.GetContext(Target{})
	if err != nil {
		t.Fatal(err)
	}
	saveAnswer(t, s, 0, s.Lessons()[0].Goal)
	if _, err := c.CheckAnswer(CheckInput{Target: Target{LessonID: 1}, Revision: old.Revision}); err == nil {
		t.Fatal("旧版本检查没有被拒绝")
	}
	current, err := c.GetContext(Target{LessonID: 1})
	if err != nil {
		t.Fatal(err)
	}
	input := CheckInput{Target: Target{SessionID: c.SessionID, LessonID: 1}, Revision: current.Revision}
	checked, err := c.CheckAnswer(input)
	if err != nil || !checked.Passed || s.State().Index != 0 || s.State().Done[0] {
		t.Fatal("只读检查改变了进度", checked, err)
	}
	first, err := c.Submit(input)
	if err != nil || !first.Advanced || first.CurrentLessonID != 2 || !s.State().Done[0] {
		t.Fatal("提交没有推进当前练习", first, err)
	}
	second, err := c.Submit(input)
	if err != nil || second.Advanced || second.CurrentLessonID != 2 || s.State().Done[1] {
		t.Fatal("重复提交推进了其他题目", second, err)
	}
	if progress := c.Progress(); progress.Completed != 1 || len(progress.CompletedLessons) != 1 || progress.Topics[0].Completed != 1 {
		t.Fatal("提交后的进度统计错误", progress)
	}
}

func TestFixedModeSubmissionsRepeatInsteadOfAdvancing(t *testing.T) {
	c, s := newCoach(t)
	s.ToggleFixed()
	for i := 0; i < 2; i++ {
		saveAnswer(t, s, 0, s.Lessons()[0].Goal)
		context, err := c.GetContext(Target{LessonID: 1})
		if err != nil || !context.FixedMode {
			t.Fatal("fixed mode is absent from context", err)
		}
		input := CheckInput{Target: Target{SessionID: c.SessionID, LessonID: 1}, Revision: context.Revision}
		result, err := c.Submit(input)
		if err != nil || !result.Repeated || result.Advanced || result.Finished || result.CurrentLessonID != 1 {
			t.Fatal("MCP submission advanced a fixed lesson", result, err)
		}
		progress := c.Progress()
		if !progress.FixedMode || progress.Completed != 1 || progress.CurrentLessonID != 1 {
			t.Fatal("fixed repeats changed completion counts", progress)
		}
		if _, err := c.Submit(input); err == nil {
			t.Fatal("old submission was accepted after the starter was restored")
		}
	}
	s.ToggleFixed()
	saveAnswer(t, s, 0, s.Lessons()[0].Goal)
	context, err := c.GetContext(Target{LessonID: 1})
	if err != nil {
		t.Fatal(err)
	}
	result, err := c.Submit(CheckInput{Target: Target{SessionID: c.SessionID, LessonID: 1}, Revision: context.Revision})
	if err != nil || !result.Advanced || result.Repeated || result.CurrentLessonID != 2 || c.Progress().FixedMode {
		t.Fatal("MCP could not resume after releasing fixed mode", result, err)
	}
}
