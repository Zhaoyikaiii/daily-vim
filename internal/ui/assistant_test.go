package ui

import (
	"os"
	"strings"
	"testing"

	"daily-vim/internal/assistant"
	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"

	tea "github.com/charmbracelet/bubbletea"
)

func TestAssistantQuestionAndReplyInTheLiveUI(t *testing.T) {
	for _, locale := range []string{"en", "zh"} {
		t.Run(locale, func(t *testing.T) {
			lang, err := i18n.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			lessons, err := catalog.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			s, err := training.New(root, lessons[:2], func(string, int, int, i18n.Bundle) error { return nil }, lang)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.Open(0); err != nil {
				t.Fatal(err)
			}
			coach := assistant.New(s, zedkeys.LoadUser())
			bridge, err := assistant.Listen(root, coach.SessionID)
			if err != nil {
				t.Fatal(err)
			}
			defer bridge.Close()
			m := &model{backend: s, coach: coach, bridge: bridge, lessons: lessons[:2], state: s.State(), lang: lang, keymap: coach.Keymap, width: 130, height: 24}
			m.initAssistant()
			m.draw()
			press(m, 'a')
			const question = "怎样删除额外的字符？q、a 和 f 有什么区别？"
			for _, key := range question {
				press(m, key)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if !m.assistantOpen || m.state.Fixed || len(coach.Questions()) != 1 || coach.Questions()[0].Snapshot.Question != question {
				t.Fatal("终端提问输入被练习快捷键截获", m.View())
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			original := coach.Questions()[0].Snapshot
			if err := os.WriteFile(original.Answer.Path, []byte(lessons[0].Goal), 0600); err != nil {
				t.Fatal(err)
			}
			m.Update(checkTick{})
			client := assistant.NewClient(root)
			var receipt assistant.Receipt
			done := make(chan error, 1)
			go func() {
				done <- client.Call(t.Context(), "reply", assistant.ReplyInput{SessionID: coach.SessionID, RequestID: 1, Revision: original.Revision, Text: strings.Repeat("按 Esc，再按 x 删除字符。\n", 18)}, &receipt)
			}()
			m.Update(bridge.Next())
			if err := <-done; err != nil || !receipt.Stale || m.state.Index != 1 {
				t.Fatalf("回复没有保留原题关系：%+v, %v", receipt, err)
			}
			if !strings.Contains(m.View(), lang.T("ui.assistant.unread")) {
				t.Fatal("缺少新回复提醒", m.View())
			}
			press(m, 'a')
			if m.hasUnreadReply() || !strings.Contains(m.View(), lang.T("ui.assistant.stale")) {
				t.Fatal("阅读回复后没有清除提醒或显示旧题说明", m.View())
			}
			for _, size := range []struct{ width, height int }{{130, 24}, {38, 10}, {24, 6}, {12, 4}} {
				renderAtSize(t, m, size.width, size.height)
				for i := 0; i < 4; i++ {
					m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
					renderAtSize(t, m, size.width, size.height)
				}
			}
		})
	}
}

func TestMCPAdditionRefreshesTheVisibleCourseWithoutSwitching(t *testing.T) {
	lang, err := i18n.Load("zh")
	if err != nil {
		t.Fatal(err)
	}
	lessons, err := catalog.Load("zh")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	s, err := training.New(root, lessons[:2], func(string, int, int, i18n.Bundle) error { return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	// Add practice after the original course has been completed. The new
	// lesson notice must replace the old completed-course status.
	for i, lesson := range s.Lessons() {
		if err := s.Open(i); err != nil {
			t.Fatal(err)
		}
		inspection, err := s.Inspect(i)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(inspection.Path, []byte(lesson.Goal), 0600); err != nil {
			t.Fatal(err)
		}
		if passed, _, err := s.Check(); !passed || err != nil {
			t.Fatal("could not finish original course", err)
		}
	}
	coach := assistant.New(s, zedkeys.LoadUser())
	bridge, err := assistant.Listen(root, coach.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	m := &model{backend: s, coach: coach, bridge: bridge, lessons: s.Lessons(), state: s.State(), lang: lang, keymap: coach.Keymap, width: 130, height: 24}
	m.initAssistant()
	m.draw()
	text := catalog.LessonText{Title: "转成大写", Topic: "g 命令", Task: "把 ready 改成 READY。", Technique: "用 gUiw 转换整个词。", Hint: "光标在 ready 上。"}
	input := assistant.AddLessonsInput{SessionID: coach.SessionID, Lessons: []catalog.Extension{{Key: "ui-uppercase", Start: "package practice\nconst mode = \"ready\"\n", Goal: "package practice\nconst mode = \"READY\"\n", Line: 2, Column: 15, Keys: "gUiw", EN: text, ZH: text}}}
	client := assistant.NewClient(root)
	var receipt assistant.AddLessonsResult
	done := make(chan error, 1)
	go func() { done <- client.Call(t.Context(), "add_lessons", input, &receipt) }()
	m.Update(bridge.Next())
	if err := <-done; err != nil || receipt.Added != 1 || len(m.lessons) != 3 || len(m.state.Done) != 3 || m.state.Index != 1 {
		t.Fatal("MCP addition failed to refresh the UI", receipt, err)
	}
	if !strings.Contains(m.View(), "2/3") || !strings.Contains(m.View(), lang.T("ui.status.lessonsAdded", 1)) {
		t.Fatal("new lesson count and notice are not visible", m.View())
	}
	press(m, '3')
	if m.selection != 2 || !strings.Contains(m.View(), text.Title) {
		t.Fatal("new lesson is absent from the list", m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	context, err := coach.GetContext(assistant.Target{SessionID: coach.SessionID, LessonID: 3})
	if err != nil || context.Answer.Answer != input.Lessons[0].Start || context.Title != text.Title || context.Answer.Passed {
		t.Fatal("new lesson could not be opened and inspected", context, err)
	}
}
