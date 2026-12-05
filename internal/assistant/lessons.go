package assistant

import "errors"

func (c *Coach) AddLessons(input AddLessonsInput) (AddLessonsResult, error) {
	if input.SessionID == "" || input.SessionID != c.SessionID {
		return AddLessonsResult{}, errors.New("supply session_id from a fresh get_context call")
	}
	lessons, err := c.session.AddLessons(input.Lessons)
	if err != nil {
		return AddLessonsResult{}, err
	}
	result := AddLessonsResult{SessionID: c.SessionID, CurrentLessonID: c.session.State().Index + 1,
		Total: len(c.session.Lessons()), CatalogPath: c.session.ExtensionsPath(), Lessons: lessons}
	for _, lesson := range lessons {
		if lesson.Created {
			result.Added++
		}
	}
	return result, nil
}
