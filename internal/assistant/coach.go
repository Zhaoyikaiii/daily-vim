package assistant

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"daily-vim/internal/recording"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
)

// Coach 的方法均由 TUI 事件循环调用，训练进度只有一个所有者。
type Coach struct {
	SessionID string
	Keymap    zedkeys.Keymap
	Recorder  *recording.Manager
	session   *training.Session
	hints     map[int]int
	questions []*Question
}

func New(session *training.Session, keymap zedkeys.Keymap) *Coach {
	return &Coach{SessionID: rand.Text(), Keymap: keymap, session: session, hints: map[int]int{}}
}

func (c *Coach) target(t Target) (int, *Question, error) {
	if t.SessionID != "" && t.SessionID != c.SessionID {
		return 0, nil, errors.New("the trainer restarted; get the current context again")
	}
	if t.RequestID != 0 {
		if t.LessonID != 0 || t.RequestID < 1 || t.RequestID > len(c.questions) {
			return 0, nil, errors.New("use a known positive request_id without lesson_id")
		}
		q := c.questions[t.RequestID-1]
		return q.Snapshot.LessonID - 1, q, nil
	}
	index := c.session.State().Index
	if t.LessonID != 0 {
		index = t.LessonID - 1
	}
	if index < 0 || index >= len(c.session.Lessons()) {
		return 0, nil, errors.New("lesson_id is outside the course")
	}
	return index, nil, nil
}

func (c *Coach) revision(index int, answer training.Inspection) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%s:%s", c.SessionID, index, c.session.Language().Locale, answer.AnswerSHA256))))
}

func (c *Coach) snapshot(index int) (Context, error) {
	answer, err := c.session.Inspect(index)
	if err != nil {
		return Context{}, err
	}
	lesson := c.session.Lessons()[index]
	result := Context{
		SessionID: c.SessionID, LessonID: index + 1, CurrentLessonID: c.session.State().Index + 1,
		Revision: c.revision(index, answer), Language: c.session.Language().Locale,
		Title: lesson.Title, Topic: lesson.Topic, Task: lesson.Task, Technique: lesson.Practice,
		StarterCode: lesson.Start, StartingCursor: Cursor{lesson.Line, lesson.Column},
		SavedOnly: true, Answer: answer, Keymap: c.Keymap.Overview(), HintLevel: c.hints[index],
		SeenHints: []string{}, History: []Message{}, TUIHintsVisible: true, hint: lesson.Hint, keys: lesson.Keys,
		Overrides: []BindingOverride{},
	}
	for _, check := range lesson.KeyChecks {
		if action, ok := c.Keymap.LessonOverride(check.Key); ok {
			override := BindingOverride{Key: check.Key, Action: action}
			if action == check.Action && c.Keymap.AlternativeAvailable(check.Alternative) {
				override.Alternative = check.Alternative
			}
			result.Overrides = append(result.Overrides, override)
		}
	}
	for level := 1; level <= result.HintLevel; level++ {
		result.SeenHints = append(result.SeenHints, hintText(result, level))
	}
	for _, q := range c.questions {
		if q.Snapshot.LessonID == index+1 && q.Reply != "" {
			result.History = append(result.History, Message{"user", q.Snapshot.Question}, Message{"assistant", q.Reply})
		}
	}
	if len(result.History) > 12 {
		result.History = result.History[len(result.History)-12:]
	}
	if c.Recorder != nil {
		status := c.Recorder.Status()
		result.Recording = &status
		attempts, err := c.Recorder.Store.List(recording.ListInput{LessonID: index + 1, Limit: 1})
		if err != nil {
			return Context{}, err
		}
		if len(attempts.Attempts) != 0 {
			result.LatestAttemptID = attempts.Attempts[0].AttemptID
		}
	}
	return result, nil
}

func (c *Coach) GetContext(t Target) (Context, error) {
	if t.RequestID == 0 && t.LessonID == 0 {
		for i := len(c.questions) - 1; i >= 0; i-- {
			if c.questions[i].Reply == "" {
				t.RequestID = c.questions[i].ID
				break
			}
		}
	}
	index, q, err := c.target(t)
	if err != nil {
		return Context{}, err
	}
	current, err := c.snapshot(index)
	if err != nil || q == nil {
		return current, err
	}
	result := q.Snapshot
	result.AlreadyReplied = q.Reply != ""
	result.CurrentLessonID = current.CurrentLessonID
	result.Recording = current.Recording
	result.Stale = current.Revision != result.Revision || current.CurrentLessonID != result.LessonID
	return result, nil
}

func (c *Coach) CheckAnswer(input CheckInput) (CheckResult, error) {
	index, _, err := c.target(input.Target)
	if err != nil {
		return CheckResult{}, err
	}
	answer, err := c.session.Inspect(index)
	if err != nil {
		return CheckResult{}, err
	}
	result := CheckResult{SessionID: c.SessionID, LessonID: index + 1, Revision: c.revision(index, answer), Inspection: answer}
	if input.Revision != "" && input.Revision != result.Revision {
		return CheckResult{}, errors.New("the saved answer changed; get a fresh lesson context")
	}
	return result, nil
}

func hintText(context Context, level int) string {
	switch level {
	case 1:
		return context.Technique
	case 2:
		return context.hint
	default:
		return context.keys
	}
}

func (c *Coach) GetHint(input HintInput) (HintResult, error) {
	if input.Level < 1 || input.Level > 3 {
		return HintResult{}, errors.New("level must be 1, 2, or 3")
	}
	index, q, err := c.target(input.Target)
	if err != nil {
		return HintResult{}, err
	}
	snapshot, err := c.snapshot(index)
	if err != nil {
		return HintResult{}, err
	}
	if q != nil {
		snapshot = q.Snapshot
	}
	c.hints[index] = max(c.hints[index], input.Level)
	var hints []string
	for level := 1; level <= input.Level; level++ {
		hints = append(hints, hintText(snapshot, level))
	}
	if q != nil {
		q.Snapshot.HintLevel = max(q.Snapshot.HintLevel, input.Level)
		q.Snapshot.SeenHints = nil
		for level := 1; level <= q.Snapshot.HintLevel; level++ {
			q.Snapshot.SeenHints = append(q.Snapshot.SeenHints, hintText(q.Snapshot, level))
		}
	}
	return HintResult{c.SessionID, index + 1, input.Level, strings.Join(hints, "\n\n")}, nil
}

func cleanText(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text))
}

func (c *Coach) Ask(text string) (*Question, error) {
	text = cleanText(text)
	if text == "" || len(text) > 1200 {
		return nil, errors.New("question must contain 1 to 1200 UTF-8 bytes")
	}
	snapshot, err := c.snapshot(c.session.State().Index)
	if err != nil {
		return nil, err
	}
	id := len(c.questions) + 1
	snapshot.RequestID, snapshot.Question = id, text
	q := &Question{ID: id, Snapshot: snapshot}
	c.questions = append(c.questions, q)
	return q, nil
}

func (c *Coach) Reply(input ReplyInput) (Receipt, error) {
	_, q, err := c.target(Target{SessionID: input.SessionID, RequestID: input.RequestID})
	if err != nil {
		return Receipt{}, err
	}
	text := cleanText(input.Text)
	if input.SessionID == "" || input.RequestID == 0 || text == "" || len(text) > 8000 {
		return Receipt{}, errors.New("supply session_id, a positive request_id and 1 to 8000 UTF-8 bytes of text")
	}
	if input.Revision != q.Snapshot.Revision {
		return Receipt{}, errors.New("reply revision must match the original question context")
	}
	if q.Reply != "" {
		if q.Reply != text {
			return Receipt{}, errors.New("this question already has a different reply")
		}
		return Receipt{q.ID, "delivered", q.Stale}, nil
	}
	current, err := c.GetContext(Target{RequestID: q.ID})
	if err != nil {
		return Receipt{}, err
	}
	q.Reply, q.Stale = text, current.Stale
	return Receipt{q.ID, "delivered", q.Stale}, nil
}

func (c *Coach) Progress() Progress {
	state := c.session.State()
	result := Progress{SessionID: c.SessionID, CurrentLessonID: state.Index + 1, Total: len(state.Done), CompletedLessons: []int{}, Topics: []TopicProgress{}}
	for i, lesson := range c.session.Lessons() {
		if len(result.Topics) == 0 || result.Topics[len(result.Topics)-1].Topic != lesson.Topic {
			result.Topics = append(result.Topics, TopicProgress{Topic: lesson.Topic})
		}
		topic := &result.Topics[len(result.Topics)-1]
		topic.Total++
		if state.Done[i] {
			result.Completed++
			topic.Completed++
			result.CompletedLessons = append(result.CompletedLessons, i+1)
		}
	}
	return result
}

func (c *Coach) Submit(input CheckInput) (Submission, error) {
	if input.LessonID == 0 || input.SessionID == "" || input.Revision == "" || input.RequestID != 0 {
		return Submission{}, errors.New("supply session_id, lesson_id and revision from a fresh context")
	}
	check, err := c.CheckAnswer(input)
	if err != nil {
		return Submission{}, err
	}
	state := c.session.State()
	result := Submission{CheckResult: check, CurrentLessonID: state.Index + 1}
	if state.Done[input.LessonID-1] {
		result.Finished = c.Progress().Completed == len(state.Done)
		return result, nil
	}
	if input.LessonID != state.Index+1 {
		return Submission{}, errors.New("only the active lesson can be submitted")
	}
	if !check.Passed {
		return result, nil
	}
	result.Advanced, result.Finished, err = c.session.Submit(check.AnswerSHA256)
	result.CurrentLessonID = c.session.State().Index + 1
	if err != nil {
		if !result.Advanced {
			return Submission{}, err
		}
		result.OpenError = err.Error()
	}
	return result, nil
}

func (c *Coach) Questions() []*Question { return c.questions }

func (c *Coach) StartRecording() (recording.Status, error) {
	if c.Recorder == nil {
		return recording.Status{}, errors.New("recording is not enabled; start the trainer and run make recorder")
	}
	index := c.session.State().Index
	answer, err := c.session.Inspect(index)
	if err != nil {
		return recording.Status{}, err
	}
	lesson := c.session.Lessons()[index]
	attempt := recording.Attempt{
		SessionID: c.SessionID, LessonID: index + 1, Title: lesson.Title, Topic: lesson.Topic, Language: c.session.Language().Locale,
		ExpectedCursor: recording.Cursor{Line: lesson.Line, Column: lesson.Column}, Start: answer,
		SuggestedKeys: lesson.Keys, StarterCode: lesson.Start, Keymap: c.Keymap.Overview(),
	}
	return c.Recorder.Start(attempt, lesson.Goal)
}

func (c *Coach) StopRecording(reason string) error {
	if c.Recorder == nil {
		return nil
	}
	return c.Recorder.Stop(reason)
}
