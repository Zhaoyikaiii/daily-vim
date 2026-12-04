package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Session stores the active lesson for the workspace's single training session.
type Session struct{ ent.Schema }

func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").Immutable(),
		field.Int("current_lesson").Positive(),
		field.Enum("locale").Values("en", "zh").Default("en"),
	}
}
