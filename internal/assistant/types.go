// Package assistant 为终端练习和 MCP 提供同一会话中的指导数据。
package assistant

import (
	"daily-vim/internal/catalog"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
)

type Target struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session ID returned by get_context; rejects a restarted trainer."`
	LessonID  int    `json:"lesson_id,omitempty" jsonschema:"One-based lesson number; defaults to the active lesson."`
	RequestID int    `json:"request_id,omitempty" jsonschema:"Original TUI question ID; omit lesson_id when selecting a question."`
}

type CheckInput struct {
	Target
	Revision string `json:"revision,omitempty" jsonschema:"Revision from get_context; rejects a changed saved answer."`
}

type HintInput struct {
	Target
	Level int `json:"level" jsonschema:"1 for technique, 2 for a cursor/action hint, 3 for the complete suggested keys."`
}

type ReplyInput struct {
	SessionID string `json:"session_id" jsonschema:"Session ID returned by get_context."`
	RequestID int    `json:"request_id" jsonschema:"Original question ID returned by get_context."`
	Revision  string `json:"revision" jsonschema:"Exact context revision used to write this reply."`
	Text      string `json:"text" jsonschema:"Guidance for the learner, in the context language; at most 8000 UTF-8 bytes."`
}

type SubmitInput struct {
	SessionID string `json:"session_id" jsonschema:"Session ID from a fresh get_context call."`
	LessonID  int    `json:"lesson_id" jsonschema:"One-based active lesson number from get_context."`
	Revision  string `json:"revision" jsonschema:"Exact saved-answer revision to submit."`
}

type AddLessonsInput struct {
	SessionID string              `json:"session_id" jsonschema:"Session ID from get_context; a running trainer is required."`
	Lessons   []catalog.Extension `json:"lessons" jsonschema:"Append 1–20 bilingual lessons, at most 512 KiB per batch. Stable keys deduplicate identical retries."`
}

type AddLessonsResult struct {
	SessionID       string                 `json:"session_id"`
	CurrentLessonID int                    `json:"current_lesson_id"`
	Added           int                    `json:"added"`
	Total           int                    `json:"total"`
	CatalogPath     string                 `json:"catalog_path"`
	Lessons         []training.AddedLesson `json:"lessons"`
}

type BindingOverride struct {
	Key         string `json:"key"`
	Action      string `json:"action"`
	Alternative string `json:"alternative,omitempty"`
}

type Cursor struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Context struct {
	SessionID       string              `json:"session_id"`
	LessonID        int                 `json:"lesson_id"`
	CurrentLessonID int                 `json:"current_lesson_id"`
	RequestID       int                 `json:"request_id,omitempty"`
	Question        string              `json:"question,omitempty"`
	AlreadyReplied  bool                `json:"already_replied"`
	Stale           bool                `json:"stale"`
	Revision        string              `json:"revision"`
	Language        string              `json:"language"`
	Title           string              `json:"title"`
	Topic           string              `json:"topic"`
	Task            string              `json:"task"`
	Technique       string              `json:"technique"`
	StarterCode     string              `json:"starter_code"`
	StartingCursor  Cursor              `json:"starting_cursor"`
	SavedOnly       bool                `json:"saved_only"`
	Answer          training.Inspection `json:"answer"`
	Keymap          zedkeys.Overview    `json:"keymap"`
	Overrides       []BindingOverride   `json:"lesson_binding_overrides"`
	HintLevel       int                 `json:"requested_hint_level"`
	SeenHints       []string            `json:"requested_hints"`
	History         []Message           `json:"history"`
	TUIHintsVisible bool                `json:"tui_shows_suggested_keys"`
	FixedMode       bool                `json:"fixed_mode"`

	hint, keys string
}

type CheckResult struct {
	SessionID string `json:"session_id"`
	LessonID  int    `json:"lesson_id"`
	Revision  string `json:"revision"`
	training.Inspection
}

type HintResult struct {
	SessionID string `json:"session_id"`
	LessonID  int    `json:"lesson_id"`
	Level     int    `json:"level"`
	Text      string `json:"text"`
}

type Receipt struct {
	RequestID int    `json:"request_id"`
	Status    string `json:"status"`
	Stale     bool   `json:"stale"`
}

type TopicProgress struct {
	Topic     string `json:"topic"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
}

type Progress struct {
	FixedMode        bool            `json:"fixed_mode"`
	SessionID        string          `json:"session_id"`
	CurrentLessonID  int             `json:"current_lesson_id"`
	Completed        int             `json:"completed"`
	Total            int             `json:"total"`
	CompletedLessons []int           `json:"completed_lessons"`
	Topics           []TopicProgress `json:"topics"`
}

type Submission struct {
	CheckResult
	Advanced        bool   `json:"advanced"`
	Repeated        bool   `json:"repeated"`
	Finished        bool   `json:"finished"`
	CurrentLessonID int    `json:"current_lesson_id"`
	OpenError       string `json:"open_error,omitempty"`
}

type Question struct {
	ID       int
	Snapshot Context
	Reply    string
	Stale    bool
}
