package store

import (
	"context"

	"daily-vim/ent"
)

// Save replaces the snapshot atomically. Unchanged completions keep their
// original timestamps; resetting a lesson removes just its completion row.
func (s *Store) Save(current int, done []int) error {
	ctx := context.Background()
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = tx.Session.UpdateOneID(sessionID).SetCurrentLesson(current).Exec(ctx)
	if ent.IsNotFound(err) {
		err = tx.Session.Create().SetID(sessionID).SetCurrentLesson(current).Exec(ctx)
	}
	if err != nil {
		return err
	}
	if err := reconcileCompletions(ctx, tx, done); err != nil {
		return err
	}
	return tx.Commit()
}

func reconcileCompletions(ctx context.Context, tx *ent.Tx, done []int) error {
	existing, err := tx.Completion.Query().IDs(ctx)
	if err != nil {
		return err
	}
	toAdd := make(map[int]bool, len(done))
	for _, id := range done {
		toAdd[id] = true
	}
	for _, id := range existing {
		if !toAdd[id] {
			if err := tx.Completion.DeleteOneID(id).Exec(ctx); err != nil {
				return err
			}
		}
		delete(toAdd, id)
	}
	for id := range toAdd {
		if err := tx.Completion.Create().SetID(id).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
