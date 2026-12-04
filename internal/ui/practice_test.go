package ui

import (
	"strings"
	"testing"

	"daily-vim/internal/catalog"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestTaskStaysVisibleAcrossPanelsAndScroll(t *testing.T) {
	m, _ := newTestModel(t, "en", 3)
	m.lessons[0] = Lesson{
		Title: "Edit a path", Task: "Remove the extra slash.", Topic: "Small edits",
		Practice: "Delete one character with x.",
		Hint:     "Use x. " + strings.Repeat("Delete the character. ", 20), Keys: "x",
	}
	m.lessons[1] = Lesson{Title: "Fix a port", Task: "Set the port to 80.", Practice: "Replace a digit with r.", Topic: "Small edits"}
	m.lessons[2] = Lesson{Title: "Rename a field", Task: "Rename size to bytes.", Practice: "Use ciw to change a word.", Topic: "Word motions"}
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 9})
	for _, key := range []rune{'a', 'h', 'j', 'j'} {
		press(m, key)
		if !strings.Contains(m.View(), "What to do · Remove the extra slash.") {
			t.Fatalf("task vanished after %q:\n%s", key, m.View())
		}
		if key == 'h' && !strings.Contains(m.View(), "Use x.") {
			t.Fatalf("hint vanished in short terminal:\n%s", m.View())
		}
	}
	if m.scroll == 0 {
		t.Fatal("the hint did not scroll")
	}
	press(m, '2')
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), m.lessons[1].Task) || !strings.Contains(m.View(), m.lessons[1].Practice) || strings.Contains(m.View(), m.lessons[0].Practice) {
		t.Fatal("manual navigation did not update the task and tip", m.View())
	}
	m.Update(checkTick{})
	if !strings.Contains(m.View(), m.lessons[2].Task) || !strings.Contains(m.View(), m.lessons[2].Practice) || strings.Contains(m.View(), m.lessons[1].Practice) {
		t.Fatal("automatic advancement did not update the task and tip", m.View())
	}
	if !strings.Contains(m.View(), "Lesson 002 passed") || !strings.Contains(m.View(), "Stage 2/2") {
		t.Fatal("stage or pass status did not advance", m.View())
	}
}

func TestWrappedPracticeIsFullyReadableInAShortPane(t *testing.T) {
	m, _ := newTestModel(t, "zh", 1)
	lesson := Lesson{
		Title: "清理路径", Task: "去掉多余的斜杠。",
		Practice: "光标落在多余字符上时，按 x 删除它；在其他位置遇到相同的修改时，按点号就可以重复。",
		Keys:     "x",
	}
	m.lessons[0] = lesson
	m.Update(tea.WindowSizeMsg{Width: 24, Height: 6})
	tip := ansi.Wrap(m.lang.T("ui.practice.tip", lesson.Practice), m.width, "")
	lines := strings.Split(tip, "\n")
	next := 0
	for i := 0; i <= m.maxScroll && next < len(lines); i++ {
		for _, line := range strings.Split(m.View(), "\n") {
			if next < len(lines) && line == lines[next] {
				next++
			}
		}
		press(m, 'j')
	}
	if len(lines) < 2 || next != len(lines) {
		t.Fatalf("read %d of %d wrapped teaching lines", next, len(lines))
	}
	press(m, 'a')
	if !strings.Contains(m.View(), "\nx\n") {
		t.Fatal("the key sequence did not come into view on demand", m.View())
	}
}

func TestRealExercisesShowTasksWithoutCodePreviews(t *testing.T) {
	for _, locale := range []string{"en", "zh"} {
		t.Run(locale, func(t *testing.T) {
			lessons, err := catalog.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			m, _ := newTestModel(t, locale, len(lessons))
			m.lessons = lessons
			m.Update(tea.WindowSizeMsg{Width: 160, Height: 24})
			for i, lesson := range lessons[:2] {
				if i > 0 {
					m.Update(checkTick{})
				}
				if !strings.Contains(m.View(), lesson.Task) {
					t.Fatalf("missing current %s task for lesson %d", locale, i+1)
				}
				renderedTip := ansi.Wrap(m.lang.T("ui.practice.tip", lesson.Practice), m.width, "")
				if lesson.Practice == "" || !strings.Contains(m.View(), lesson.Task+"\n"+renderedTip+"\n"+m.practiceStatus().text) {
					t.Fatalf("missing %s teaching text between task and status for lesson %d:\n%s", locale, i+1, m.View())
				}
				initial := m.View()
				press(m, 'g')
				if m.View() != initial {
					t.Fatal("g changed the exercise view")
				}
				for _, key := range []rune{'g', 'h', 'a'} {
					press(m, key)
					for _, source := range []string{lesson.Start, lesson.Goal} {
						for _, line := range strings.Split(strings.TrimSpace(source), "\n") {
							if line != "" && strings.Contains(m.View(), line) {
								t.Fatalf("unexpected code line %q after pressing %c", line, key)
							}
						}
					}
				}
			}
		})
	}
}

func TestProgressAndSavedFeedback(t *testing.T) {
	m, _ := newTestModel(t, "zh", 100)
	m.lessons[0] = Lesson{Title: "改正端口", Task: "将端口改为 80。", Practice: "r 可以在普通模式替换一个字符。", Topic: "基础编辑"}
	m.draw()
	if !strings.Contains(m.View(), "本题任务 · 将端口改为 80。") || !strings.Contains(m.View(), "等待保存") {
		t.Fatal("missing localized instruction or waiting status", m.View())
	}
	m.feedback = "第 3 行仍与目标不同。"
	m.draw()
	if !strings.Contains(m.View(), m.lessons[0].Practice+"\n已检查 · 第 3 行") || strings.Contains(m.View(), "等待保存") {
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
