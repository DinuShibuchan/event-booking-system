package repository

import (
	"context"
	"time"

	"event-booking-system/ent"
	"event-booking-system/internal/model"
)

// VenueRepository defines persistence operations for Venue entities.
type VenueRepository interface {
	Create(ctx context.Context, name, address string, maxCapacity int) (*ent.Venue, error)
	GetByID(ctx context.Context, id int) (*ent.Venue, error)
	List(ctx context.Context, page model.PaginationParams) ([]*ent.Venue, int, error)
	Update(ctx context.Context, id int, name, address *string, maxCapacity *int) (*ent.Venue, error)
	Delete(ctx context.Context, id int) error
	HasEvents(ctx context.Context, id int) (bool, error)
}

// EventCreateParams holds validated fields for creating an Event.
type EventCreateParams struct {
	Name          string
	Description   string
	EventDate     time.Time
	StartTime     string
	EndTime       string
	VenueID       int
	TotalCapacity int
	Status        string
}

// EventUpdateParams holds optional fields for updating an Event.
type EventUpdateParams struct {
	Name             *string
	Description      *string
	EventDate        *time.Time
	StartTime        *string
	EndTime          *string
	VenueID          *int
	TotalCapacity    *int
	AvailableTickets *int
	Status           *string
}

// EventRepository defines persistence operations for Event entities.
type EventRepository interface {
	Create(ctx context.Context, params EventCreateParams) (*ent.Event, error)
	GetByID(ctx context.Context, id int) (*ent.Event, error)
	List(ctx context.Context, filter model.EventFilter) ([]*ent.Event, int, error)
	Update(ctx context.Context, id int, params EventUpdateParams) (*ent.Event, error)
	Delete(ctx context.Context, id int) error
	HasConfirmedBookings(ctx context.Context, id int) (bool, error)
	ListUpcoming(ctx context.Context, now time.Time, page model.PaginationParams) ([]*ent.Event, int, error)
	ListAvailable(ctx context.Context, page model.PaginationParams) ([]*ent.Event, int, error)
	ListFullCapacity(ctx context.Context, page model.PaginationParams) ([]*ent.Event, int, error)
	GetTicketStatsPerEvent(ctx context.Context) ([]model.EventTicketStatsResponse, error)
}

// AttendeeRepository defines persistence operations for Attendee entities.
type AttendeeRepository interface {
	Create(ctx context.Context, name, email, phone string) (*ent.Attendee, error)
	GetByID(ctx context.Context, id int) (*ent.Attendee, error)
	GetByEmail(ctx context.Context, email string) (*ent.Attendee, error)
	List(ctx context.Context, page model.PaginationParams) ([]*ent.Attendee, int, error)
	Update(ctx context.Context, id int, name, email, phone *string) (*ent.Attendee, error)
	GetTopBookers(ctx context.Context) ([]model.TopBookerResponse, error)
}

// BookingRepository defines persistence and transactional operations for Booking entities.
type BookingRepository interface {
	CreateBookingTx(ctx context.Context, attendeeID, eventID, numTickets int) (*ent.Booking, error)
	CancelBookingTx(ctx context.Context, bookingID int) (*ent.Booking, error)
	GetByID(ctx context.Context, id int) (*ent.Booking, error)
	ListByEvent(ctx context.Context, eventID int, page model.PaginationParams) ([]*ent.Booking, int, error)
	ListByAttendee(ctx context.Context, attendeeID int, page model.PaginationParams) ([]*ent.Booking, int, error)
}
