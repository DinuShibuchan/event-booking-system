package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Booking holds the schema definition for the Booking entity.
type Booking struct {
	ent.Schema
}

// Fields of the Booking.
func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.Int("attendee_id").
			Positive(),
		field.Int("event_id").
			Positive(),
		field.Int("num_tickets").
			Positive(),
		field.Time("booking_date").
			Default(time.Now).
			Immutable(),
		field.Enum("status").
			Values("confirmed", "cancelled").
			Default("confirmed"),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Booking.
func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("attendee", Attendee.Type).
			Ref("bookings").
			Field("attendee_id").
			Unique().
			Required(),
		edge.From("event", Event.Type).
			Ref("bookings").
			Field("event_id").
			Unique().
			Required(),
	}
}

// Indexes of the Booking.
func (Booking) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("attendee_id"),
		index.Fields("event_id"),
		index.Fields("status"),
	}
}
