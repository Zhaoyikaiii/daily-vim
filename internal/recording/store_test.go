package recording

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
)

// 日志用例只验证持久化与统计，不将构造的事件当作真实系统采集结果。
func recordingFixture(t *testing.T) (*Store, Attempt, []Event) {
	t.Helper()
	root := t.TempDir()
	store := NewStore(root)
	path := filepath.Join(root, "lesson.go")
	const start = "package practice\nconst portt = 8080\n"
	const goal = "package practice\nconst port = 8080\n"
	if err := os.WriteFile(path, []byte(start), 0600); err != nil {
		t.Fatal(err)
	}
	end := training.InspectContent(path, []byte(goal), start, goal)
	attempt := Attempt{
		Version: 1, ID: "fixture-attempt", SessionID: "fixture-session", LessonID: 1, Title: "Remove an extra letter", Topic: "Small edits", Language: "en",
		CreatedMS: 900, StartedMS: 1000, EndedMS: 2250, Phase: "stopped", EndReason: "passed", Scope: "zed_process",
		CursorSource: "lesson_start_hint_only", ModeSource: "unavailable", ExpectedCursor: Cursor{2, 11},
		Start: training.InspectContent(path, []byte(start), start, goal), End: &end, StarterCode: start, SuggestedKeys: "x",
		Keymap: zedkeys.Parse([]byte(`[]`)).Overview(), Limitations: []string{"editor_focus_unverified", "vim_mode_unobserved"},
	}
	endText := goal
	events := []Event{
		{Seq: 1, TimeMS: 1000, Kind: "ready", AnswerHash: attempt.Start.AnswerSHA256},
		{Seq: 2, TimeMS: 1100, Kind: "key_down", Key: "h"},
		{Seq: 3, TimeMS: 1150, Kind: "key_down", Key: "h", Repeat: true},
		{Seq: 4, TimeMS: 1200, Kind: "key_down", Key: "l"},
		{Seq: 5, TimeMS: 1300, Kind: "paused"},
		{Seq: 6, TimeMS: 1800, Kind: "resumed"},
		{Seq: 7, TimeMS: 1900, Kind: "mouse_down", Key: "left"},
		{Seq: 8, TimeMS: 2000, Kind: "key_down", Key: "v", Modifiers: []string{"cmd"}},
		{Seq: 9, TimeMS: 2100, Kind: "gap", Reason: "event_tap_timeout"},
		{Seq: 10, TimeMS: 2200, Kind: "key_down", Key: "x"},
		{Seq: 11, TimeMS: 2300, Kind: "key_down", Key: "n"},
		{Seq: 12, TimeMS: 2400, Kind: "stopped", Reason: "passed", CutoffMS: 2250, AnswerHash: end.AnswerSHA256, AnswerText: &endText},
	}
	dir, err := store.dir(attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := store.save(attempt); err != nil {
		t.Fatal(err)
	}
	writeEvents(t, filepath.Join(dir, "events.jsonl"), events)
	return store, attempt, events
}

func writeEvents(t *testing.T, path string, events []Event) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if err := json.NewEncoder(file).Encode(event); err != nil {
			t.Fatal(err)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSavedRecordingMetricsAndLessonBoundary(t *testing.T) {
	store, attempt, _ := recordingFixture(t)
	detail, err := store.Detail(AttemptInput{attempt.ID})
	if err != nil {
		t.Fatal(err)
	}
	metrics := detail.Metrics
	if metrics.KeyDowns != 5 || metrics.NonRepeatKeys != 4 || metrics.AutoRepeats != 1 || metrics.MouseClicks != 1 || metrics.AppPauses != 1 {
		t.Fatal("按键事件、长按与鼠标统计发生混淆", metrics)
	}
	if metrics.WallMS != 1250 || metrics.ActiveMS != 750 || metrics.MaxKeyGapMS != 200 || metrics.ExcludedEvents != 1 {
		t.Fatal("应用外暂停时间或按键间隔计算错误", metrics)
	}
	if len(metrics.RepeatedRuns) != 1 || metrics.RepeatedRuns[0].Chord != "h" || metrics.RepeatedRuns[0].Count != 2 {
		t.Fatal("重复按键段计算错误", metrics.RepeatedRuns)
	}
	for _, flag := range []string{"editor_focus_unverified", "vim_mode_unobserved", "mouse_input", "clipboard_contents_unobserved", "incomplete_input_trace"} {
		if !slices.Contains(metrics.QualityFlags, flag) {
			t.Fatal("缺少复盘限制说明", flag, metrics.QualityFlags)
		}
	}
	for _, tc := range []struct {
		after, limit, count, next int
		more                      bool
	}{{0, 3, 3, 3, true}, {3, 3, 3, 6, true}, {10, 3, 1, 12, false}, {12, 3, 0, 12, false}} {
		got, err := store.Trace(TraceInput{AttemptInput: AttemptInput{attempt.ID}, AfterSeq: tc.after, Limit: tc.limit})
		if err != nil || len(got.Events) != tc.count || got.NextSeq != tc.next || got.HasMore != tc.more {
			t.Fatalf("分页从 %d 开始：%+v, %v", tc.after, got, err)
		}
		for _, event := range got.Events {
			if event.Seq == 11 {
				t.Fatal("保存边界后的下一题按键混入了当前题")
			}
		}
	}
	for _, tc := range []struct{ lesson, count int }{{0, 1}, {1, 1}, {2, 0}} {
		got, err := store.List(ListInput{LessonID: tc.lesson})
		if err != nil || len(got.Attempts) != tc.count {
			t.Fatal("题目筛选失败", got, err)
		}
	}
}

func TestRecordingQualityReportsUnobservableOrEmptyIntervals(t *testing.T) {
	for _, tc := range []struct {
		name   string
		start  int64
		end    int64
		events []Event
		flag   string
	}{
		{"录制开始前已经保存", 2000, 1000, []Event{{Seq: 1, TimeMS: 2000, Kind: "ready"}}, "capture_started_after_attempt_boundary"},
		{"系统时间调整", 1000, 3000, []Event{{Seq: 1, TimeMS: 2000, Kind: "key_down", Key: "x"}, {Seq: 2, TimeMS: 1500, Kind: "key_down", Key: "y"}}, "clock_moved_backwards"},
		{"没有任何按键", 1000, 2000, []Event{}, "no_key_events"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := analyze(Attempt{StartedMS: tc.start, EndedMS: tc.end, Limitations: []string{}}, tc.events, false, 3000)
			if !slices.Contains(got.QualityFlags, tc.flag) || got.WallMS < 0 || got.ActiveMS < 0 {
				t.Fatal("未报告无法可靠评价的录制区间", got)
			}
		})
	}
}

func TestOfflineTraceRecoversNativeBoundaryAfterTrainerExit(t *testing.T) {
	store, attempt, _ := recordingFixture(t)
	attempt.Phase, attempt.StartedMS, attempt.EndedMS, attempt.End, attempt.EndReason = "recording", 0, 0, nil, ""
	if err := store.save(attempt); err != nil {
		t.Fatal(err)
	}
	detail, err := store.Detail(AttemptInput{attempt.ID})
	if err != nil || detail.Attempt.EndedMS != 2250 || detail.Attempt.StartedMS != 1000 || detail.Attempt.EndReason != "passed" || detail.Metrics.KeyDowns != 5 || !slices.Contains(detail.Metrics.QualityFlags, "metadata_finalization_incomplete") {
		t.Fatal("训练器退出后未从录制器日志恢复结束边界", detail, err)
	}
	trace, err := store.Trace(TraceInput{AttemptInput: AttemptInput{attempt.ID}, AfterSeq: 10})
	if err != nil || len(trace.Events) != 1 || trace.Events[0].Kind != "stopped" {
		t.Fatal("训练器退出后混入了边界外的按键", trace, err)
	}
	// Reading recordings is read-only: recovery must not rewrite the metadata.
	unchanged, err := store.load(attempt.ID)
	if err != nil || unchanged.EndedMS != 0 {
		t.Fatal("离线复盘意外修改了录制文件", unchanged, err)
	}
}

func TestRecordingReaderHandlesPartialWritesAndRejectsCorruption(t *testing.T) {
	for _, tc := range []struct {
		name    string
		partial bool
		corrupt bool
	}{{"完整日志", false, false}, {"写到一半的末尾事件", true, false}, {"序号不连续", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			store, attempt, events := recordingFixture(t)
			dir, _ := store.dir(attempt.ID)
			path := filepath.Join(dir, "events.jsonl")
			if tc.corrupt {
				events[3].Seq = 99
				writeEvents(t, path, events)
			}
			if tc.partial {
				file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.WriteString(`{"seq":13`); err != nil {
					t.Fatal(err)
				}
				file.Close()
			}
			detail, err := store.Detail(AttemptInput{attempt.ID})
			if (err != nil) != tc.corrupt {
				t.Fatal("损坏日志的错误处理不正确", err)
			}
			if err == nil && detail.Metrics.TrailingPartial != tc.partial {
				t.Fatal("没有区分已经写完的事件与正在写入的末尾", detail.Metrics)
			}
		})
	}
	store, attempt, _ := recordingFixture(t)
	for _, id := range []string{"", "../outside", "/absolute", "one/two"} {
		if _, err := store.Detail(AttemptInput{id}); err == nil {
			t.Fatal("接受了无效记录标识", id)
		}
	}
	if _, err := store.Trace(TraceInput{AttemptInput: AttemptInput{attempt.ID}, Limit: 501}); err == nil {
		t.Fatal("未限制单次轨迹返回数量")
	}
}

func TestRecorderControllerReadsCompleteLinesAndPreservesSavedSnapshot(t *testing.T) {
	store, attempt, events := recordingFixture(t)
	dir, _ := store.dir(attempt.ID)
	path := filepath.Join(dir, "events.jsonl")
	first, err := json.Marshal(events[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, first[:len(first)/2], 0600); err != nil {
		t.Fatal(err)
	}
	attempt.Phase, attempt.StartedMS, attempt.EndedMS, attempt.End = "starting", 0, 0, nil
	manager := &Manager{Store: store, active: &attempt, goal: "package practice\nconst port = 8080\n", status: Status{Phase: "starting"}}
	if err := manager.drain(); err != nil || manager.seq != 0 || manager.offset != 0 {
		t.Fatal("控制器读取了未完成的 JSON 行", err)
	}
	writeEvents(t, path, events)
	if err := manager.drain(); err != nil || !manager.stopped || manager.active.Phase != "stopped" || manager.active.EndedMS != 2250 || manager.active.End == nil || !manager.active.End.Passed {
		t.Fatalf("结束事件未保留保存时的答案：%+v, %v", manager.active, err)
	}
	if err := manager.drain(); err != nil || manager.seq != len(events) {
		t.Fatal("增量读取重复处理了旧事件", err)
	}
}

func TestRecorderStopPublishesBoundaryEvenWhenAnswerWasRemoved(t *testing.T) {
	for _, remove := range []bool{false, true} {
		store, attempt, _ := recordingFixture(t)
		attempt.Phase, attempt.End, attempt.EndedMS = "recording", nil, 0
		manager := &Manager{Store: store, active: &attempt, goal: "package practice\nconst port = 8080\n", status: Status{Phase: "recording"}}
		if remove {
			if err := os.Remove(attempt.Start.Path); err != nil {
				t.Fatal(err)
			}
		}
		err := manager.Stop("manual")
		if (err != nil) != remove || !manager.stopSent || manager.status.Phase != "stopping" {
			t.Fatal("停止录制状态不正确", err, manager.status)
		}
		dir, _ := store.dir(attempt.ID)
		data, err := os.ReadFile(filepath.Join(dir, "stop.json"))
		if err != nil || !strings.Contains(string(data), `"manual"`) {
			t.Fatal("草稿文件删除后未能发送停止请求", err)
		}
	}
}
