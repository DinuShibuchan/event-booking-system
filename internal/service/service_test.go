package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"event-booking-system/ent"
	"event-booking-system/internal/model"
	"event-booking-system/internal/repository"
)

type mockVenueRepo struct {
	venues    map[int]*ent.Venue
	hasEvents map[int]bool
}

func (m *mockVenueRepo) Create(_ context.Context, name, address string, maxCapacity int) (*ent.Venue, error) {
	id := len(m.venues) + 1
	v := &ent.Venue{ID: id, Name: name, Address: address, MaxCapacity: maxCapacity}
	m.venues[id] = v
	return v, nil
}

func (m *mockVenueRepo) GetByID(_ context.Context, id int) (*ent.Venue, error) {
	v, ok := m.venues[id]
	if !ok {
		return nil, model.NewAppError(model.ErrNotFound, "venue %d not found", id)
	}
	return v, nil
}

func (m *mockVenueRepo) List(_ context.Context, _ model.PaginationParams) ([]*ent.Venue, int, error) {
	return nil, 0, nil
}

func (m *mockVenueRepo) Update(_ context.Context, id int, _, _ *string, _ *int) (*ent.Venue, error) {
	return m.GetByID(context.Background(), id)
}

func (m *mockVenueRepo) Delete(_ context.Context, id int) error {
	delete(m.venues, id)
	return nil
}

func (m *mockVenueRepo) HasEvents(_ context.Context, id int) (bool, error) {
	return m.hasEvents[id], nil
}

type mockEventRepo struct {
	events    map[int]*ent.Event
	hasBooked map[int]bool
}

func (m *mockEventRepo) Create(_ context.Context, p repository.EventCreateParams) (*ent.Event, error) {
	id := len(m.events) + 1
	ev := &ent.Event{
		ID:               id,
		Name:             p.Name,
		Description:      p.Description,
		EventDate:        p.EventDate,
		StartTime:        p.StartTime,
		EndTime:          p.EndTime,
		VenueID:          p.VenueID,
		TotalCapacity:    p.TotalCapacity,
		AvailableTickets: p.TotalCapacity,
	}
	m.events[id] = ev
	return ev, nil
}

func (m *mockEventRepo) GetByID(_ context.Context, id int) (*ent.Event, error) {
	ev, ok := m.events[id]
	if !ok {
		return nil, model.NewAppError(model.ErrNotFound, "event %d not found", id)
	}
	return ev, nil
}

func (m *mockEventRepo) List(_ context.Context, _ model.EventFilter) ([]*ent.Event, int, error) {
	return nil, 0, nil
}

func (m *mockEventRepo) Update(_ context.Context, id int, _ repository.EventUpdateParams) (*ent.Event, error) {
	return m.GetByID(context.Background(), id)
}

func (m *mockEventRepo) Delete(_ context.Context, id int) error {
	delete(m.events, id)
	return nil
}

func (m *mockEventRepo) HasConfirmedBookings(_ context.Context, id int) (bool, error) {
	return m.hasBooked[id], nil
}

func (m *mockEventRepo) ListUpcoming(_ context.Context, _ time.Time, _ model.PaginationParams) ([]*ent.Event, int, error) {
	return nil, 0, nil
}

func (m *mockEventRepo) ListAvailable(_ context.Context, _ model.PaginationParams) ([]*ent.Event, int, error) {
	return nil, 0, nil
}

func (m *mockEventRepo) ListFullCapacity(_ context.Context, _ model.PaginationParams) ([]*ent.Event, int, error) {
	return nil, 0, nil
}

func (m *mockEventRepo) GetTicketStatsPerEvent(_ context.Context) ([]model.EventTicketStatsResponse, error) {
	return nil, nil
}

type mockAttendeeRepo struct {
	byEmail map[string]*ent.Attendee
}

func (m *mockAttendeeRepo) Create(_ context.Context, name, email, phone string) (*ent.Attendee, error) {
	a := &ent.Attendee{ID: len(m.byEmail) + 1, Name: name, Email: email, Phone: phone}
	m.byEmail[email] = a
	return a, nil
}

func (m *mockAttendeeRepo) GetByID(_ context.Context, _ int) (*ent.Attendee, error) {
	return nil, model.ErrNotFound
}

func (m *mockAttendeeRepo) GetByEmail(_ context.Context, email string) (*ent.Attendee, error) {
	a, ok := m.byEmail[email]
	if !ok {
		return nil, model.NewAppError(model.ErrNotFound, "not found")
	}
	return a, nil
}

func (m *mockAttendeeRepo) List(_ context.Context, _ model.PaginationParams) ([]*ent.Attendee, int, error) {
	return nil, 0, nil
}

func (m *mockAttendeeRepo) Update(_ context.Context, _ int, _, _, _ *string) (*ent.Attendee, error) {
	return nil, nil
}

func (m *mockAttendeeRepo) GetTopBookers(_ context.Context) ([]model.TopBookerResponse, error) {
	return nil, nil
}

func TestVenueService_DeleteWithEventsBlocked(t *testing.T) {
	repo := &mockVenueRepo{
		venues:    map[int]*ent.Venue{1: {ID: 1, Name: "Hall A", Address: "123 St", MaxCapacity: 100}},
		hasEvents: map[int]bool{1: true},
	}
	svc := NewVenueService(repo)

	err := svc.Delete(context.Background(), 1)
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestEventService_CreateValidation(t *testing.T) {
	venueRepo := &mockVenueRepo{
		venues: map[int]*ent.Venue{1: {ID: 1, Name: "Hall A", Address: "123 St", MaxCapacity: 100}},
	}
	eventRepo := &mockEventRepo{events: map[int]*ent.Event{}}
	svc := &eventService{
		eventRepo: eventRepo,
		venueRepo: venueRepo,
		nowFunc:   func() time.Time { return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) },
	}

	tests := []struct {
		name    string
		req     model.CreateEventRequest
		wantErr error
	}{
		{
			name: "past event date",
			req: model.CreateEventRequest{
				Name: "Past Conf", EventDate: "2026-11-30", StartTime: "09:00", EndTime: "17:00", VenueID: 1, TotalCapacity: 50,
			},
			wantErr: model.ErrValidation,
		},
		{
			name: "end time before start time",
			req: model.CreateEventRequest{
				Name: "Bad Time", EventDate: "2026-12-15", StartTime: "17:00", EndTime: "09:00", VenueID: 1, TotalCapacity: 50,
			},
			wantErr: model.ErrValidation,
		},
		{
			name: "exceeds venue capacity",
			req: model.CreateEventRequest{
				Name: "Too Big", EventDate: "2026-12-15", StartTime: "09:00", EndTime: "17:00", VenueID: 1, TotalCapacity: 150,
			},
			wantErr: model.ErrValidation,
		},
		{
			name: "missing venue",
			req: model.CreateEventRequest{
				Name: "No Venue", EventDate: "2026-12-15", StartTime: "09:00", EndTime: "17:00", VenueID: 99, TotalCapacity: 50,
			},
			wantErr: model.ErrInvalidReference,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.req)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestEventService_UpdateCapacityBelowBooked(t *testing.T) {
	venueRepo := &mockVenueRepo{
		venues: map[int]*ent.Venue{1: {ID: 1, Name: "Hall A", Address: "123 St", MaxCapacity: 200}},
	}
	eventRepo := &mockEventRepo{
		events: map[int]*ent.Event{
			1: {
				ID: 1, Name: "Conf", EventDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
				StartTime: "10:00", EndTime: "16:00", VenueID: 1, TotalCapacity: 100, AvailableTickets: 20, // 80 booked
			},
		},
	}
	svc := NewEventService(eventRepo, venueRepo)

	newCap := 50
	_, err := svc.Update(context.Background(), 1, model.UpdateEventRequest{TotalCapacity: &newCap})
	if !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation when reducing capacity below booked tickets, got %v", err)
	}
}

func TestAttendeeService_EmailValidationAndDuplicate(t *testing.T) {
	repo := &mockAttendeeRepo{byEmail: map[string]*ent.Attendee{}}
	svc := NewAttendeeService(repo)

	if _, err := svc.Create(context.Background(), model.CreateAttendeeRequest{
		Name: "Alice", Email: "not-an-email", Phone: "1234567890",
	}); !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid email, got %v", err)
	}

	created, err := svc.Create(context.Background(), model.CreateAttendeeRequest{
		Name: "Alice", Email: "  ALICE@Example.COM ", Phone: "1234567890",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.Email != "alice@example.com" {
		t.Fatalf("expected normalized email alice@example.com, got %q", created.Email)
	}

	if _, err := svc.Create(context.Background(), model.CreateAttendeeRequest{
		Name: "Alice Clone", Email: "alice@example.com", Phone: "0987654321",
	}); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate email, got %v", err)
	}
}

func TestServices_RejectNonPositiveIDsAndEmptyUpdates(t *testing.T) {
	venueRepo := &mockVenueRepo{venues: map[int]*ent.Venue{1: {ID: 1, Name: "Hall", Address: "1 St", MaxCapacity: 100}}}
	eventRepo := &mockEventRepo{events: map[int]*ent.Event{}}
	attendeeRepo := &mockAttendeeRepo{byEmail: map[string]*ent.Attendee{}}

	venueSvc := NewVenueService(venueRepo)
	eventSvc := NewEventService(eventRepo, venueRepo)
	attendeeSvc := NewAttendeeService(attendeeRepo)

	if _, err := venueSvc.GetByID(context.Background(), 0); !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation for venue id=0, got %v", err)
	}
	if _, err := venueSvc.Update(context.Background(), 1, model.UpdateVenueRequest{}); !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty venue update, got %v", err)
	}
	if _, err := eventSvc.GetByID(context.Background(), -1); !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation for event id=-1, got %v", err)
	}
	if _, err := eventSvc.Update(context.Background(), 1, model.UpdateEventRequest{}); !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty event update, got %v", err)
	}
	if _, err := attendeeSvc.Update(context.Background(), 1, model.UpdateAttendeeRequest{}); !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty attendee update, got %v", err)
	}
}
