// Package recording 保存官方 Zed 的外部按键录制及可供 MCP 复盘的数据。
package recording

import (
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
)

type Event struct {
	HelperPID  int      `json:"helper_pid,omitempty"`
	Seq        int      `json:"seq"`
	TimeMS     int64    `json:"time_ms"`
	Kind       string   `json:"kind"`
	Key        string   `json:"key,omitempty"`
	KeyCode    int      `json:"key_code,omitempty"`
	Text       string   `json:"text,omitempty"`
	Modifiers  []string `json:"modifiers,omitempty"`
	Repeat     bool     `json:"repeat,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Message    string   `json:"message,omitempty"`
	CutoffMS   int64    `json:"cutoff_ms,omitempty"`
	AnswerHash string   `json:"answer_sha256,omitempty"`
	AnswerText *string  `json:"answer_text,omitempty"`
	ZedVersion string   `json:"zed_version,omitempty"`
}

type Cursor struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

type Attempt struct {
	Version        int                  `json:"version"`
	ID             string               `json:"attempt_id"`
	SessionID      string               `json:"session_id"`
	LessonID       int                  `json:"lesson_id"`
	Title          string               `json:"title"`
	Topic          string               `json:"topic"`
	Language       string               `json:"language"`
	CreatedMS      int64                `json:"created_ms"`
	StartedMS      int64                `json:"started_ms,omitempty"`
	EndedMS        int64                `json:"ended_ms,omitempty"`
	Phase          string               `json:"phase"`
	EndReason      string               `json:"end_reason,omitempty"`
	Error          string               `json:"error,omitempty"`
	Scope          string               `json:"scope"`
	Source         string               `json:"source"`
	ZedVersion     string               `json:"zed_version,omitempty"`
	CursorSource   string               `json:"cursor_source"`
	ModeSource     string               `json:"mode_source"`
	ExpectedCursor Cursor               `json:"expected_starting_cursor"`
	Start          training.Inspection  `json:"start_answer"`
	End            *training.Inspection `json:"end_answer,omitempty"`
	SuggestedKeys  string               `json:"suggested_keys"`
	StarterCode    string               `json:"starter_code"`
	Keymap         zedkeys.Overview     `json:"keymap"`
	Limitations    []string             `json:"limitations"`
}

type Summary struct {
	AttemptID string `json:"attempt_id"`
	LessonID  int    `json:"lesson_id"`
	Title     string `json:"title"`
	Phase     string `json:"phase"`
	CreatedMS int64  `json:"created_ms"`
	EndReason string `json:"end_reason,omitempty"`
}

type ListInput struct {
	LessonID int `json:"lesson_id,omitempty" jsonschema:"One-based lesson number; omit to list recordings for all lessons."`
	Limit    int `json:"limit,omitempty" jsonschema:"Maximum recordings to return, from 1 to 100; defaults to 20."`
}

type ListResult struct {
	Attempts []Summary `json:"attempts"`
}

type AttemptInput struct {
	AttemptID string `json:"attempt_id" jsonschema:"Attempt ID returned by list_attempts or the live context."`
}

type TraceInput struct {
	AttemptInput
	AfterSeq int `json:"after_seq,omitempty" jsonschema:"Return events after this sequence number; defaults to 0."`
	Limit    int `json:"limit,omitempty" jsonschema:"Maximum events, from 1 to 500; defaults to 100."`
}

type TraceResult struct {
	AttemptID       string  `json:"attempt_id"`
	Events          []Event `json:"events"`
	NextSeq         int     `json:"next_seq"`
	HasMore         bool    `json:"has_more"`
	TrailingPartial bool    `json:"trailing_partial_event"`
}

type ChordCount struct {
	Chord string `json:"chord"`
	Count int    `json:"count"`
}

type RepeatedRun struct {
	Chord   string `json:"chord"`
	FromSeq int    `json:"from_seq"`
	ToSeq   int    `json:"to_seq"`
	Count   int    `json:"count"`
}

type Metrics struct {
	KeyDowns        int           `json:"key_down_events"`
	NonRepeatKeys   int           `json:"non_repeat_key_downs"`
	AutoRepeats     int           `json:"auto_repeat_events"`
	MouseClicks     int           `json:"mouse_clicks"`
	AppPauses       int           `json:"application_pauses"`
	WallMS          int64         `json:"wall_duration_ms"`
	ActiveMS        int64         `json:"active_application_ms"`
	MaxKeyGapMS     int64         `json:"max_key_gap_ms"`
	TopChords       []ChordCount  `json:"top_chords"`
	RepeatedRuns    []RepeatedRun `json:"repeated_chord_runs"`
	QualityFlags    []string      `json:"quality_flags"`
	TrailingPartial bool          `json:"trailing_partial_event"`
	ExcludedEvents  int           `json:"events_after_boundary"`
}

type Detail struct {
	Attempt Attempt `json:"attempt"`
	Metrics Metrics `json:"metrics"`
}

type Status struct {
	AttemptID string `json:"attempt_id,omitempty"`
	LessonID  int    `json:"lesson_id,omitempty"`
	Phase     string `json:"phase"`
	Events    int    `json:"events"`
	Error     string `json:"error,omitempty"`
}

type control struct {
	OwnerPID   int    `json:"owner_pid"`
	AnswerPath string `json:"answer_path"`
	GoalSHA256 string `json:"goal_sha256"`
	OutputPath string `json:"output_path"`
	StopPath   string `json:"stop_path"`
}

type stopControl struct {
	Reason   string `json:"reason"`
	CutoffMS int64  `json:"cutoff_ms"`
}
