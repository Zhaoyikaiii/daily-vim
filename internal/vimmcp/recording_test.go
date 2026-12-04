package vimmcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"daily-vim/internal/recording"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
)

func TestMCPReviewsSavedRecordingWithoutRunningTrainer(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "recordings", "recording-fixture")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const start = "package practice\nconst portt = 8080\n"
	const goal = "package practice\nconst port = 8080\n"
	end := training.InspectContent("lesson.go", []byte(goal), start, goal)
	attempt := recording.Attempt{
		Version: 1, ID: "recording-fixture", SessionID: "ended-session", LessonID: 1, Title: "Remove a letter", Topic: "Small edits", Language: "en",
		CreatedMS: 900, StartedMS: 1000, EndedMS: 1500, Phase: "stopped", EndReason: "passed", Scope: "zed_process", CursorSource: "lesson_start_hint_only", ModeSource: "unavailable",
		Start: training.InspectContent("lesson.go", []byte(start), start, goal), End: &end,
		Keymap: zedkeys.Parse([]byte(`[]`)).Overview(), StarterCode: start, SuggestedKeys: "x", Limitations: []string{"editor_focus_unverified", "vim_mode_unobserved"},
	}
	data, err := json.Marshal(attempt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "attempt.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []recording.Event{
		{Seq: 1, TimeMS: 1000, Kind: "ready"},
		{Seq: 2, TimeMS: 1100, Kind: "key_down", Key: "x"},
		{Seq: 3, TimeMS: 1500, Kind: "stopped", CutoffMS: 1500, Reason: "passed"},
	} {
		if err := json.NewEncoder(file).Encode(event); err != nil {
			t.Fatal(err)
		}
	}
	file.Close()
	session := connectMCP(t, root)
	var listed recording.ListResult
	callTool(t, session, "list_attempts", recording.ListInput{LessonID: 1}, &listed)
	if len(listed.Attempts) != 1 || listed.Attempts[0].AttemptID != attempt.ID {
		t.Fatal("离线记录列表不正确", listed)
	}
	var detail recording.Detail
	callTool(t, session, "get_attempt", recording.AttemptInput{AttemptID: attempt.ID}, &detail)
	if detail.Metrics.KeyDowns != 1 || detail.Attempt.End == nil || !detail.Attempt.End.Passed || detail.Attempt.ModeSource != "unavailable" {
		t.Fatal("离线复盘数据或观测范围不正确", detail)
	}
	var trace recording.TraceResult
	callTool(t, session, "get_trace", recording.TraceInput{AttemptInput: recording.AttemptInput{AttemptID: attempt.ID}, AfterSeq: 1, Limit: 1}, &trace)
	if len(trace.Events) != 1 || trace.Events[0].Key != "x" || !trace.HasMore || trace.NextSeq != 2 {
		t.Fatal("轨迹分页失败", trace)
	}
}
