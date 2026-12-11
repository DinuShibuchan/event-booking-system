package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Attendee holds the schema definition for the Attendee entity.
type Attendee struct {
	ent.Schema
}

// Fields of the Attendee.
func (Attendee) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(150),
		field.String("email").
			NotEmpty().
			MaxLen(254).
			Unique(),
		field.String("phone").
			NotEmpty().
			MaxLen(30),
		field.Time("registered_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Attendee.
func (Attendee) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("bookings", Booking.Type),
	}
}

// Indexes of the Attendee.
func (Attendee) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").Unique(),
	}
}
