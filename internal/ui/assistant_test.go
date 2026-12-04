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
			const question = "怎样删除额外的字符？q 和 a 有什么区别？"
			for _, key := range question {
				press(m, key)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if !m.assistantOpen || len(coach.Questions()) != 1 || coach.Questions()[0].Snapshot.Question != question {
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
