package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const sweepFrames = 8

type passTransition struct {
	from, to int
	finished bool
	frame    int
}

// Keep each timer attached to its pass. A later pass or manual navigation
// can replace the header before a previously scheduled tick is delivered.
type transitionTick struct{ effect *passTransition }

func (p *passTransition) nextTick() tea.Cmd {
	delay := 70 * time.Millisecond
	if p.frame == sweepFrames {
		delay = 750 * time.Millisecond
	}
	return tea.Tick(delay, func(time.Time) tea.Msg { return transitionTick{effect: p} })
}

func (m *model) animatePass(msg transitionTick) tea.Cmd {
	p := m.transition
	if p == nil || p != msg.effect {
		return nil
	}
	if p.frame == sweepFrames {
		m.transition = nil
		m.draw()
		return nil
	}
	p.frame++
	m.draw()
	return p.nextTick()
}

func (m *model) passHeader(width int) row {
	p := m.transition
	left := m.lang.T("ui.pass.from", p.from+1)
	right := m.lang.T("ui.pass.to", p.to+1)
	count := m.lang.T("ui.header.count", m.completed(), len(m.lessons))
	if p.finished {
		left, right = m.lang.T("ui.pass.complete"), ""
	}
	// Keep both lesson numbers on small screens. Use the space between them
	// for the sweep and show the course total only when it fits alongside.
	if ansi.StringWidth(left+right)+8 > width {
		left, right = fmt.Sprintf("✓ %03d", p.from+1), fmt.Sprintf("%03d", p.to+1)
		if p.finished {
			left, right = fmt.Sprintf("✓ %d/%d", len(m.lessons), len(m.lessons)), ""
		}
	}
	trackWidth := min(16, width-ansi.StringWidth(left+right)-4)
	banner := left
	if trackWidth >= 2 {
		banner += "  " + p.track(trackWidth)
	} else if right != "" {
		banner += " →"
	}
	if right != "" {
		banner += "  " + right
	}
	if width >= ansi.StringWidth(banner+count)+4 {
		banner = alignEnds(banner, count, width)
	}
	return row{ansi.Truncate(banner, width, "…"), "1;32"}
}

func (p *passTransition) track(width int) string {
	head := (width - 1) * p.frame / sweepFrames
	return strings.Repeat("━", head) + "▶" + strings.Repeat("─", width-head-1)
}
