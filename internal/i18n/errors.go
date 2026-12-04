package i18n

// Retain the message arguments so an error that's already on screen can
// follow a language switch without repeating the action that failed.
type messageError struct {
	original string
	key      string
	args     []any
}

func (e *messageError) Error() string { return e.original }

func (b Bundle) Error(key string, args ...any) error {
	return &messageError{original: b.T(key, args...), key: key, args: args}
}

func LocalizeError(err error, lang Bundle) string {
	if err == nil {
		return ""
	}
	if message, ok := err.(*messageError); ok {
		return lang.T(message.key, message.args...)
	}
	return err.Error()
}
