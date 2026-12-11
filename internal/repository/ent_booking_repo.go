package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"event-booking-system/ent"
	"event-booking-system/ent/booking"
	"event-booking-system/ent/event"
	"event-booking-system/internal/model"
)

type entBookingRepository struct {
	client *ent.Client
}

// NewEntBookingRepository creates an Ent-backed BookingRepository.
func NewEntBookingRepository(client *ent.Client) BookingRepository {
	return &entBookingRepository{client: client}
}

func rollbackTx(tx *ent.Tx) {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		slog.Error("failed to rollback transaction", "error", err)
	}
}

func queryBookingWithRelations(ctx context.Context, client *ent.BookingClient, id int) (*ent.Booking, error) {
	b, err := client.Query().
		Where(booking.ID(id)).
		WithAttendee().
		WithEvent(func(q *ent.EventQuery) {
			q.WithVenue()
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "booking %d not found", id)
	}
	return b, err
}

// CreateBookingTx executes ticket booking inside a database transaction.
// It checks attendee and event existence, verifies event status, and performs
// an atomic conditional update on available_tickets to prevent overbooking.
func (r *entBookingRepository) CreateBookingTx(ctx context.Context, attendeeID, eventID, numTickets int) (*ent.Booking, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin booking transaction: %w", err)
	}
	defer rollbackTx(tx)

	if _, err := tx.Attendee.Get(ctx, attendeeID); err != nil {
		if ent.IsNotFound(err) {
			return nil, model.NewAppError(model.ErrInvalidReference, "attendee %d not found", attendeeID)
		}
		return nil, err
	}

	ev, err := tx.Event.Get(ctx, eventID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, model.NewAppError(model.ErrInvalidReference, "event %d not found", eventID)
		}
		return nil, err
	}

	if ev.Status != event.StatusUpcoming && ev.Status != event.StatusOngoing {
		return nil, model.NewAppError(model.ErrEventNotBookable, "event %d has status %q and cannot be booked", eventID, ev.Status)
	}

	if ev.AvailableTickets < numTickets {
		return nil, model.NewAppError(model.ErrInsufficientTickets, "requested %d tickets, only %d available", numTickets, ev.AvailableTickets)
	}

	// Atomic conditional decrement ensures concurrent transactions cannot overbook.
	affected, err := tx.Event.Update().
		Where(
			event.ID(eventID),
			event.AvailableTicketsGTE(numTickets),
		).
		AddAvailableTickets(-numTickets).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, model.NewAppError(model.ErrInsufficientTickets, "insufficient tickets available for event %d", eventID)
	}

	created, err := tx.Booking.Create().
		SetAttendeeID(attendeeID).
		SetEventID(eventID).
		SetNumTickets(numTickets).
		SetStatus(booking.StatusConfirmed).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	result, err := queryBookingWithRelations(ctx, tx.Booking, created.ID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit booking transaction: %w", err)
	}

	return result, nil
}

// CancelBookingTx cancels a confirmed booking and restores available tickets atomically.
func (r *entBookingRepository) CancelBookingTx(ctx context.Context, bookingID int) (*ent.Booking, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cancellation transaction: %w", err)
	}
	defer rollbackTx(tx)

	b, err := tx.Booking.Get(ctx, bookingID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, model.NewAppError(model.ErrNotFound, "booking %d not found", bookingID)
		}
		return nil, err
	}

	if b.Status == booking.StatusCancelled {
		return nil, model.NewAppError(model.ErrAlreadyCancelled, "booking %d is already cancelled", bookingID)
	}

	affected, err := tx.Booking.Update().
		Where(
			booking.ID(bookingID),
			booking.StatusEQ(booking.StatusConfirmed),
		).
		SetStatus(booking.StatusCancelled).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, model.NewAppError(model.ErrAlreadyCancelled, "booking %d is already cancelled", bookingID)
	}

	if _, err := tx.Event.UpdateOneID(b.EventID).
		AddAvailableTickets(b.NumTickets).
		Save(ctx); err != nil {
		return nil, err
	}

	result, err := queryBookingWithRelations(ctx, tx.Booking, bookingID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit cancellation transaction: %w", err)
	}

	return result, nil
}

func (r *entBookingRepository) GetByID(ctx context.Context, id int) (*ent.Booking, error) {
	return queryBookingWithRelations(ctx, r.client.Booking, id)
}

func (r *entBookingRepository) ListByEvent(ctx context.Context, eventID int, page model.PaginationParams) ([]*ent.Booking, int, error) {
	query := r.client.Booking.Query().
		Where(booking.EventID(eventID)).
		WithAttendee().
		WithEvent(func(q *ent.EventQuery) {
			q.WithVenue()
		}).
		Order(ent.Desc(booking.FieldBookingDate), ent.Desc(booking.FieldID))

	return r.paginateBookings(ctx, query, page)
}

func (r *entBookingRepository) ListByAttendee(ctx context.Context, attendeeID int, page model.PaginationParams) ([]*ent.Booking, int, error) {
	query := r.client.Booking.Query().
		Where(booking.AttendeeID(attendeeID)).
		WithAttendee().
		WithEvent(func(q *ent.EventQuery) {
			q.WithVenue()
		}).
		Order(ent.Desc(booking.FieldBookingDate), ent.Desc(booking.FieldID))

	return r.paginateBookings(ctx, query, page)
}

func (r *entBookingRepository) paginateBookings(ctx context.Context, query *ent.BookingQuery, page model.PaginationParams) ([]*ent.Booking, int, error) {
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	items, err := query.
		Offset(page.Offset()).
		Limit(page.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
