package training

import (
	"errors"

	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
)

func (s *Session) Language() i18n.Bundle { return s.lang }

// ConfigureLanguage uses the saved preference unless the caller supplies one.
func (s *Session) ConfigureLanguage(request string) error {
	saved, err := s.store.Locale()
	if err != nil {
		return err
	}
	if request == "" {
		request = saved
	}
	if request == "" {
		request = i18n.Default
	}
	lang, lessons, err := s.localizedCourse(request)
	if err != nil {
		return err
	}
	if saved != lang.Locale {
		if err := s.store.SetLocale(lang.Locale); err != nil {
			return err
		}
	}
	s.lang, s.lessons = lang, lessons
	return nil
}

// SetLanguage changes the active course and persists the selection for the next run.
func (s *Session) SetLanguage(locale string) error { return s.ConfigureLanguage(locale) }

func (s *Session) localizedCourse(locale string) (i18n.Bundle, []catalog.Lesson, error) {
	if locale == s.lang.Locale {
		return s.lang, s.lessons, nil
	}
	lang, err := i18n.Load(locale)
	if err != nil {
		return i18n.Bundle{}, nil, err
	}
	lessons, err := catalog.Load(lang.Locale)
	if err != nil {
		return i18n.Bundle{}, nil, err
	}
	if len(lessons) < s.baseCount {
		return i18n.Bundle{}, nil, errors.New(s.lang.T("ui.error.progress"))
	}
	lessons = lessons[:s.baseCount:s.baseCount]
	for _, lesson := range s.extensions {
		lessons = append(lessons, lesson.Lesson(lang.Locale))
	}
	return lang, lessons, nil
}
