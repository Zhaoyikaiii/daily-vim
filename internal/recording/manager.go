package recording

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"daily-vim/internal/training"
)

type Manager struct {
	Store     *Store
	helper    string
	active    *Attempt
	goal      string
	process   <-chan error
	offset    int64
	seq       int
	status    Status
	stopSent  bool
	stopped   bool
	helperPID int
}

func NewManager(drafts, helper string) *Manager {
	return &Manager{Store: NewStore(drafts), helper: helper, status: Status{Phase: "idle"}}
}

func (m *Manager) Status() Status { return m.status }

func (m *Manager) Active() bool { return m.active != nil }

func normalizedHash(text string) string {
	text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	return fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
}

func (m *Manager) Start(attempt Attempt, goal string) (Status, error) {
	if m.active != nil {
		return m.status, errors.New("a recording is already active")
	}
	if err := checkHelper(m.helper); err != nil {
		return m.status, err
	}
	if attempt.Start.Passed {
		return m.status, errors.New("reset the completed lesson before recording another attempt")
	}
	attempt.Version, attempt.ID, attempt.CreatedMS = 1, rand.Text(), time.Now().UnixMilli()
	attempt.Phase, attempt.Scope = "starting", "zed_process"
	attempt.Source = "macos_passive_event_tap"
	attempt.ModeSource, attempt.CursorSource = "unavailable", "lesson_start_hint_only"
	attempt.Limitations = []string{"editor_focus_unverified", "vim_mode_unobserved", "live_cursor_unobserved", "input_method_unobserved", "completion_and_formatting_unobserved"}
	dir, err := m.Store.dir(attempt.ID)
	if err != nil {
		return m.status, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return m.status, err
	}
	if err := m.Store.save(attempt); err != nil {
		return m.status, err
	}
	for _, name := range []string{"events.jsonl", "helper.log"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			return m.status, err
		}
	}
	config := control{OwnerPID: os.Getpid(), AnswerPath: attempt.Start.Path, GoalSHA256: normalizedHash(goal), OutputPath: filepath.Join(dir, "events.jsonl"), StopPath: filepath.Join(dir, "stop.json")}
	controlPath := filepath.Join(dir, "control.json")
	if err := writeJSON(controlPath, config); err != nil {
		return m.status, err
	}
	m.active, m.goal, m.offset, m.seq, m.stopSent, m.stopped = &attempt, goal, 0, 0, false, false
	m.helperPID = 0
	m.status = Status{AttemptID: attempt.ID, LessonID: attempt.LessonID, Phase: "starting"}
	m.process, err = launchHelper(m.helper, controlPath, filepath.Join(dir, "helper.log"))
	if err != nil {
		attempt.Phase, attempt.Error, attempt.EndReason, attempt.EndedMS = "failed", err.Error(), "launch_failed", time.Now().UnixMilli()
		m.status.Phase, m.status.Error = attempt.Phase, attempt.Error
		m.active = nil
		return m.status, errors.Join(err, m.Store.save(attempt))
	}
	return m.status, nil
}

// Stop 先发布结束边界；边界之后收到的事件会在复盘和统计时排除。
func (m *Manager) Stop(reason string) error {
	if m.active == nil || m.stopSent || m.stopped {
		return nil
	}
	cutoff := time.Now().UnixMilli()
	data, err := os.ReadFile(m.active.Start.Path)
	readErr := err
	var end *training.Inspection
	if err == nil {
		snapshot := training.InspectContent(m.active.Start.Path, data, m.active.StarterCode, m.goal)
		end = &snapshot
	}
	if reason == "passed" && end != nil && end.Passed {
		info, err := os.Stat(m.active.Start.Path)
		if err == nil {
			cutoff = info.ModTime().UnixMilli()
		} else {
			readErr = err
		}
	}
	dir, err := m.Store.dir(m.active.ID)
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, "stop.json"), stopControl{reason, cutoff}); err != nil {
		return err
	}
	m.stopSent, m.active.End, m.active.EndedMS, m.active.EndReason = true, end, cutoff, reason
	if readErr != nil {
		m.active.Error = "answer_read_failed"
		m.active.Limitations = append(m.active.Limitations, "end_answer_unavailable")
	}
	m.active.Phase, m.status.Phase = "stopping", "stopping"
	return errors.Join(readErr, m.Store.save(*m.active))
}

func (m *Manager) accept(event Event) error {
	if event.Seq != m.seq+1 || event.TimeMS <= 0 {
		return errors.New("invalid recorder event sequence or timestamp")
	}
	m.seq = event.Seq
	if event.HelperPID > 0 {
		m.helperPID = event.HelperPID
	}
	switch event.Kind {
	case "ready":
		m.active.StartedMS = event.TimeMS
		m.active.ZedVersion = event.ZedVersion
		if !m.stopSent {
			m.active.Phase, m.status.Phase = "recording", "recording"
		}
		if event.AnswerHash != m.active.Start.AnswerSHA256 {
			m.active.Limitations = append(m.active.Limitations, "saved_content_changed_before_capture")
		}
	case "key_down":
		m.status.Events++
	case "paused":
		if !m.stopSent {
			m.active.Phase, m.status.Phase = "paused", "paused"
		}
	case "resumed":
		if !m.stopSent {
			m.active.Phase, m.status.Phase = "recording", "recording"
		}
	case "error":
		m.active.Error, m.status.Error = event.Reason, event.Reason
		m.active.Limitations = append(m.active.Limitations, "capture_error")
	case "gap":
		m.active.Limitations = append(m.active.Limitations, "incomplete_input_trace")
	case "stopped":
		m.stopped = true
		m.active.Phase, m.active.EndReason = "stopped", event.Reason
		if m.active.Error != "" {
			m.active.Phase = "failed"
		}
		cutoff := event.TimeMS
		if event.CutoffMS > 0 {
			cutoff = event.CutoffMS
		}
		if m.active.EndedMS == 0 || cutoff < m.active.EndedMS {
			m.active.EndedMS = cutoff
		}
		if event.AnswerText != nil && m.active.End == nil {
			end := training.InspectContent(m.active.Start.Path, []byte(*event.AnswerText), m.active.StarterCode, m.goal)
			if end.AnswerSHA256 != event.AnswerHash {
				return errors.New("recorder saved-answer hash does not match its captured content")
			}
			m.active.End = &end
		}
		m.status.Phase = m.active.Phase
	}
	return nil
}

func (m *Manager) drain() error {
	dir, err := m.Store.dir(m.active.ID)
	if err != nil {
		return err
	}
	file, err := os.Open(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Seek(m.offset, io.SeekStart); err != nil {
		return err
	}
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		var event Event
		if err := json.Unmarshal(line, &event); err != nil {
			return err
		}
		if err := m.accept(event); err != nil {
			return err
		}
		m.offset += int64(len(line))
	}
	return nil
}

func (m *Manager) Poll() (bool, error) {
	if m.active == nil {
		return false, nil
	}
	before := m.status
	if err := m.drain(); err != nil {
		return true, m.abort("invalid_trace", err)
	}
	select {
	case err := <-m.process:
		m.process = nil
		if err != nil {
			return true, m.abort("launch_failed", err)
		}
	default:
	}
	if m.helperPID > 0 && !helperAlive(m.helperPID) {
		// open 只负责启动；依据助手实际 PID 判断退出，并读完退出前的最后事件。
		if err := m.drain(); err != nil {
			return true, m.abort("invalid_trace", err)
		}
		if !m.stopped {
			m.active.Phase, m.active.EndReason = "failed", "helper_exit"
			m.active.Error = "recording helper exited without a final event"
			m.active.EndedMS = time.Now().UnixMilli()
			m.active.Limitations = append(m.active.Limitations, "incomplete_input_trace")
		}
		m.status.Phase, m.status.Error = m.active.Phase, m.active.Error
		err := m.Store.save(*m.active)
		m.active = nil
		return true, err
	}
	if m.helperPID == 0 && time.Now().UnixMilli()-m.active.CreatedMS > 30_000 {
		return true, m.abort("startup_timeout", errors.New("recording helper did not report startup; inspect helper.log in the attempt directory"))
	}
	if before != m.status || m.stopped {
		if err := m.Store.save(*m.active); err != nil {
			return false, err
		}
	}
	return before != m.status, nil
}

func (m *Manager) abort(reason string, cause error) error {
	dir, err := m.Store.dir(m.active.ID)
	if err != nil {
		return errors.Join(cause, err)
	}
	stopErr := writeJSON(filepath.Join(dir, "stop.json"), stopControl{reason, time.Now().UnixMilli()})
	m.active.Phase, m.active.Error, m.active.EndReason, m.active.EndedMS = "failed", cause.Error(), reason, time.Now().UnixMilli()
	m.active.Limitations = append(m.active.Limitations, "incomplete_input_trace")
	m.status.Phase, m.status.Error = "failed", cause.Error()
	saveErr := m.Store.save(*m.active)
	m.active = nil
	return errors.Join(cause, stopErr, saveErr)
}

func (m *Manager) Close() error {
	if err := m.Stop("trainer_closed"); err != nil {
		return err
	}
	if m.active == nil {
		return nil
	}
	deadline := time.NewTimer(4 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for m.active != nil {
		if _, err := m.Poll(); err != nil {
			return err
		}
		select {
		case <-deadline.C:
			return errors.New("recording helper did not finish; its owner-process check will stop it when the trainer exits")
		case <-tick.C:
		}
	}
	return nil
}
