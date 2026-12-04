package recording

import (
	"slices"
	"sort"
	"strings"
)

func chord(event Event) string {
	keys := append(slices.Clone(event.Modifiers), event.Key)
	return strings.Join(keys, "+")
}

func analyze(attempt Attempt, events []Event, partial bool, now int64) Metrics {
	result := Metrics{TopChords: []ChordCount{}, RepeatedRuns: []RepeatedRun{}, QualityFlags: slices.Clone(attempt.Limitations), TrailingPartial: partial}
	counts := map[string]int{}
	start, end := attempt.StartedMS, attempt.EndedMS
	if end == 0 {
		end = now
	}
	var pausedAt, pausedMS, lastKeyMS, previousMS int64
	var run RepeatedRun
	flush := func() {
		if run.Count > 1 {
			result.RepeatedRuns = append(result.RepeatedRuns, run)
		}
		run = RepeatedRun{}
	}
	flag := func(value string) {
		if !slices.Contains(result.QualityFlags, value) {
			result.QualityFlags = append(result.QualityFlags, value)
		}
	}
	for _, event := range events {
		if !eligible(event, attempt) {
			result.ExcludedEvents++
			continue
		}
		if previousMS != 0 && event.TimeMS < previousMS {
			flag("clock_moved_backwards")
		}
		previousMS = event.TimeMS
		switch event.Kind {
		case "ready":
			if start == 0 {
				start = event.TimeMS
			}
		case "key_down":
			result.KeyDowns++
			if event.Repeat {
				result.AutoRepeats++
			} else {
				result.NonRepeatKeys++
			}
			key := chord(event)
			counts[key]++
			if lastKeyMS != 0 {
				result.MaxKeyGapMS = max(result.MaxKeyGapMS, event.TimeMS-lastKeyMS)
			}
			lastKeyMS = event.TimeMS
			if run.Chord == key {
				run.Count++
				run.ToSeq = event.Seq
			} else {
				flush()
				run = RepeatedRun{Chord: key, FromSeq: event.Seq, ToSeq: event.Seq, Count: 1}
			}
			if slices.Contains(event.Modifiers, "cmd") && event.Key == "v" {
				flag("clipboard_contents_unobserved")
			}
		case "mouse_down":
			result.MouseClicks++
			flag("mouse_input")
			flush()
		case "paused":
			result.AppPauses++
			pausedAt = event.TimeMS
			lastKeyMS = 0
			flush()
		case "resumed":
			if pausedAt != 0 {
				pausedMS += max(int64(0), min(event.TimeMS, end)-pausedAt)
				pausedAt = 0
			}
		case "gap", "error":
			flag("incomplete_input_trace")
			flush()
		}
	}
	flush()
	if pausedAt != 0 {
		pausedMS += max(int64(0), end-pausedAt)
	}
	if start != 0 {
		result.WallMS = max(int64(0), end-start)
		result.ActiveMS = max(int64(0), result.WallMS-pausedMS)
	}
	if start > end {
		flag("capture_started_after_attempt_boundary")
	}
	if result.KeyDowns == 0 {
		flag("no_key_events")
	}
	if partial {
		flag("trailing_partial_event")
	}
	for key, count := range counts {
		result.TopChords = append(result.TopChords, ChordCount{key, count})
	}
	sort.Slice(result.TopChords, func(i, j int) bool {
		if result.TopChords[i].Count == result.TopChords[j].Count {
			return result.TopChords[i].Chord < result.TopChords[j].Chord
		}
		return result.TopChords[i].Count > result.TopChords[j].Count
	})
	result.TopChords = result.TopChords[:min(10, len(result.TopChords))]
	return result
}
