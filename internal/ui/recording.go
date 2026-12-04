package ui

func (m *model) toggleRecording() {
	if m.coach.Recorder != nil && m.coach.Recorder.Active() {
		m.recordingError = m.coach.StopRecording("manual")
		return
	}
	_, m.recordingError = m.coach.StartRecording()
}

func (m *model) addRecordingStatus(b *block) {
	if m.recordingError != nil {
		b.add(m.lang.T("ui.recording.error", m.recordingError), warnStyle)
		return
	}
	if m.coach == nil || m.coach.Recorder == nil {
		return
	}
	status := m.coach.Recorder.Status()
	switch status.Phase {
	case "starting":
		b.add(m.lang.T("ui.recording.starting"), keyStyle)
	case "recording", "paused":
		b.add(m.lang.T("ui.recording."+status.Phase, status.LessonID, status.Events), hintStyle)
	case "stopping":
		b.add(m.lang.T("ui.recording.stopping"), mutedStyle)
	case "stopped":
		b.add(m.lang.T("ui.recording.saved", status.LessonID), okStyle)
	case "failed":
		key := "ui.recording.failure." + status.Error
		if message := m.lang.T(key); message != key {
			b.add(message, warnStyle)
		} else {
			b.add(m.lang.T("ui.recording.error", status.Error), warnStyle)
		}
	}
}
