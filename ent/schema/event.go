package schema

import (
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

var timeHHMMRegex = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// Event holds the schema definition for the Event entity.
type Event struct {
	ent.Schema
}

// Fields of the Event.
func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(200),
		field.Text("description").
			Optional().
			Default(""),
		field.Time("event_date"),
		field.String("start_time").
			NotEmpty().
			Match(timeHHMMRegex),
		field.String("end_time").
			NotEmpty().
			Match(timeHHMMRegex),
		field.Int("venue_id").
			Positive(),
		field.Int("total_capacity").
			Positive(),
		field.Int("available_tickets").
			NonNegative(),
		field.Enum("status").
			Values("upcoming", "ongoing", "completed", "cancelled").
			Default("upcoming"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Event.
func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("venue", Venue.Type).
			Ref("events").
			Field("venue_id").
			Unique().
			Required(),
		edge.To("bookings", Booking.Type),
	}
}

// Indexes of the Event.
func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name"),
		index.Fields("event_date", "status"),
		index.Fields("venue_id"),
	}
}
