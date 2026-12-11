package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Venue holds the schema definition for the Venue entity.
type Venue struct {
	ent.Schema
}

// Fields of the Venue.
func (Venue) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(150),
		field.String("address").
			NotEmpty().
			MaxLen(300),
		field.Int("max_capacity").
			Positive(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Venue.
func (Venue) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("events", Event.Type),
	}
}

// Indexes of the Venue.
func (Venue) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name"),
	}
}
