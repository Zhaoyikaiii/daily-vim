// Package store persists the workspace's current lesson and completed exercises.
package store

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"strings"

	"daily-vim/ent"
	"daily-vim/ent/completion"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

const sessionID = 1

type Store struct {
	client *ent.Client
}

func Open(path string) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", fileURL(path))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := client.Schema.Create(context.Background()); err != nil {
		client.Close()
		return nil, err
	}
	return &Store{client: client}, nil
}

func fileURL(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // A Windows drive letter needs a leading slash in a file URI.
	}
	u := url.URL{Scheme: "file", Path: path}
	query := url.Values{"_pragma": {"foreign_keys(1)", "busy_timeout(5000)"}, "_time_format": {"sqlite"}}
	u.RawQuery = query.Encode()
	return u.String()
}

func (s *Store) Close() error {
	return s.client.Close()
}

// Load reads the active lesson and completions from the same snapshot.
func (s *Store) Load() (current int, done []int, hasState bool, err error) {
	ctx := context.Background()
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return 0, nil, false, err
	}
	defer tx.Rollback()
	session, err := tx.Session.Get(ctx, sessionID)
	if ent.IsNotFound(err) {
		return 0, nil, false, nil
	}
	if err != nil {
		return 0, nil, false, err
	}
	done, err = tx.Completion.Query().Order(completion.ByID()).IDs(ctx)
	if err != nil {
		return 0, nil, false, err
	}
	return session.CurrentLesson, done, true, nil
}
