package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Completion uses the stable catalog lesson ID as its primary key.
type Completion struct{ ent.Schema }

func (Completion) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").Positive().Immutable(),
		field.Time("completed_at").Default(func() time.Time { return time.Now().UTC() }).Immutable(),
	}
}
