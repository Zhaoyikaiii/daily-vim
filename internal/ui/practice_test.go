package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestTaskStaysVisibleAcrossPanelsAndScroll(t *testing.T) {
	m, _ := newTestModel(t, "en", 3)
	m.lessons[0] = Lesson{
		Title: "Edit a path", Task: "Remove the extra slash.", Topic: "Small edits",
		Hint: "Use x.", Keys: "x", Goal: strings.Repeat("// path\n", 20),
	}
	m.lessons[1] = Lesson{Title: "Fix a port", Task: "Set the port to 80.", Topic: "Small edits"}
	m.lessons[2] = Lesson{Title: "Rename a field", Task: "Rename size to bytes.", Topic: "Word motions"}
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 9})
	for _, key := range []rune{'h', 'a', 'g', 'j', 'j'} {
		press(m, key)
		if !strings.Contains(m.View(), "What to do · Remove the extra slash.") {
			t.Fatalf("task vanished after %q:\n%s", key, m.View())
		}
		if key == 'h' && !strings.Contains(m.View(), "Use x.") {
			t.Fatalf("hint vanished in short terminal:\n%s", m.View())
		}
	}
	if m.scroll == 0 {
		t.Fatal("the preview did not scroll")
	}
	press(m, '2')
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), m.lessons[1].Task) || strings.Contains(m.View(), m.lessons[0].Task) {
		t.Fatal("manual navigation kept the old task", m.View())
	}
	m.Update(checkTick{})
	if !strings.Contains(m.View(), m.lessons[2].Task) || strings.Contains(m.View(), m.lessons[1].Task) {
		t.Fatal("automatic advancement kept the old task", m.View())
	}
	if !strings.Contains(m.View(), "Lesson 002 passed") || !strings.Contains(m.View(), "Stage 2/2") {
		t.Fatal("stage or pass status did not advance", m.View())
	}
}

func TestProgressAndSavedFeedback(t *testing.T) {
	m, _ := newTestModel(t, "zh", 100)
	m.lessons[0] = Lesson{Title: "改正端口", Task: "将端口改为 80。", Topic: "基础编辑"}
	m.draw()
	if !strings.Contains(m.View(), "本题任务 · 将端口改为 80。") || !strings.Contains(m.View(), "等待保存") {
		t.Fatal("missing localized instruction or waiting status", m.View())
	}
	m.feedback = "第 3 行仍与目标不同。"
	m.draw()
	if !strings.Contains(m.View(), "已检查 · 第 3 行") || strings.Contains(m.View(), "等待保存") {
		t.Fatal("did not distinguish a checked draft from a new exercise")
	}
	m.state.Done[10] = true
	if !strings.Contains(m.header().text, "[=") {
		t.Fatal("the first pass did not fill the progress bar")
	}
	for _, width := range []int{14, 35, 80} {
		m.width = width
		header := m.header().text
		if ansi.StringWidth(header) > width || !strings.Contains(header, "1/100") {
			t.Fatalf("header at width %d: %q", width, header)
		}
	}
}
