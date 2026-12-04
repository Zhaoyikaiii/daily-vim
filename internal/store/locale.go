package store

import (
	"context"

	"daily-vim/ent/session"
)

func (s *Store) Locale() (string, error) {
	row, err := s.client.Session.Get(context.Background(), sessionID)
	if err != nil {
		return "", err
	}
	return row.Locale.String(), nil
}

func (s *Store) SetLocale(locale string) error {
	return s.client.Session.UpdateOneID(sessionID).
		SetLocale(session.Locale(locale)).
		Exec(context.Background())
}
