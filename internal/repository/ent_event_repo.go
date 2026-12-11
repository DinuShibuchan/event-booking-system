package repository

import (
	"context"
	"time"

	"event-booking-system/ent"
	"event-booking-system/ent/booking"
	"event-booking-system/ent/event"
	"event-booking-system/internal/model"
)

type entEventRepository struct {
	client *ent.Client
}

// NewEntEventRepository creates an Ent-backed EventRepository.
func NewEntEventRepository(client *ent.Client) EventRepository {
	return &entEventRepository{client: client}
}

func (r *entEventRepository) Create(ctx context.Context, params EventCreateParams) (*ent.Event, error) {
	builder := r.client.Event.Create().
		SetName(params.Name).
		SetDescription(params.Description).
		SetEventDate(params.EventDate).
		SetStartTime(params.StartTime).
		SetEndTime(params.EndTime).
		SetVenueID(params.VenueID).
		SetTotalCapacity(params.TotalCapacity).
		SetAvailableTickets(params.TotalCapacity)

	if params.Status != "" {
		builder.SetStatus(event.Status(params.Status))
	}

	created, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, created.ID)
}

func (r *entEventRepository) GetByID(ctx context.Context, id int) (*ent.Event, error) {
	ev, err := r.client.Event.Query().
		Where(event.ID(id)).
		WithVenue().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "event %d not found", id)
	}
	return ev, err
}

func (r *entEventRepository) List(ctx context.Context, filter model.EventFilter) ([]*ent.Event, int, error) {
	query := r.client.Event.Query().WithVenue()

	if filter.Search != "" {
		query = query.Where(event.NameContainsFold(filter.Search))
	}
	if filter.Date != nil {
		startOfDay := time.Date(filter.Date.Year(), filter.Date.Month(), filter.Date.Day(), 0, 0, 0, 0, time.UTC)
		endOfDay := startOfDay.Add(24 * time.Hour)
		query = query.Where(
			event.EventDateGTE(startOfDay),
			event.EventDateLT(endOfDay),
		)
	}
	if filter.Status != "" {
		query = query.Where(event.StatusEQ(event.Status(filter.Status)))
	}

	return r.paginateEvents(ctx, query.Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldID)), filter.Pagination)
}

func (r *entEventRepository) Update(ctx context.Context, id int, params EventUpdateParams) (*ent.Event, error) {
	upd := r.client.Event.UpdateOneID(id)
	if params.Name != nil {
		upd.SetName(*params.Name)
	}
	if params.Description != nil {
		upd.SetDescription(*params.Description)
	}
	if params.EventDate != nil {
		upd.SetEventDate(*params.EventDate)
	}
	if params.StartTime != nil {
		upd.SetStartTime(*params.StartTime)
	}
	if params.EndTime != nil {
		upd.SetEndTime(*params.EndTime)
	}
	if params.VenueID != nil {
		upd.SetVenueID(*params.VenueID)
	}
	if params.TotalCapacity != nil {
		upd.SetTotalCapacity(*params.TotalCapacity)
	}
	if params.AvailableTickets != nil {
		upd.SetAvailableTickets(*params.AvailableTickets)
	}
	if params.Status != nil {
		upd.SetStatus(event.Status(*params.Status))
	}

	if _, err := upd.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, model.NewAppError(model.ErrNotFound, "event %d not found", id)
		}
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *entEventRepository) Delete(ctx context.Context, id int) error {
	err := r.client.Event.DeleteOneID(id).Exec(ctx)
	if ent.IsNotFound(err) {
		return model.NewAppError(model.ErrNotFound, "event %d not found", id)
	}
	return err
}

func (r *entEventRepository) HasConfirmedBookings(ctx context.Context, id int) (bool, error) {
	return r.client.Booking.Query().
		Where(
			booking.EventID(id),
			booking.StatusEQ(booking.StatusConfirmed),
		).
		Exist(ctx)
}

func (r *entEventRepository) ListUpcoming(ctx context.Context, now time.Time, page model.PaginationParams) ([]*ent.Event, int, error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	query := r.client.Event.Query().
		WithVenue().
		Where(
			event.StatusEQ(event.StatusUpcoming),
			event.EventDateGTE(today),
		).
		Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldStartTime))

	return r.paginateEvents(ctx, query, page)
}

func (r *entEventRepository) ListAvailable(ctx context.Context, page model.PaginationParams) ([]*ent.Event, int, error) {
	query := r.client.Event.Query().
		WithVenue().
		Where(
			event.AvailableTicketsGT(0),
			event.StatusIn(event.StatusUpcoming, event.StatusOngoing),
		).
		Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldID))

	return r.paginateEvents(ctx, query, page)
}

func (r *entEventRepository) ListFullCapacity(ctx context.Context, page model.PaginationParams) ([]*ent.Event, int, error) {
	query := r.client.Event.Query().
		WithVenue().
		Where(event.AvailableTicketsEQ(0)).
		Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldID))

	return r.paginateEvents(ctx, query, page)
}

func (r *entEventRepository) GetTicketStatsPerEvent(ctx context.Context) ([]model.EventTicketStatsResponse, error) {
	var aggRows []struct {
		EventID int `json:"event_id"`
		Sum     int `json:"sum"`
	}
	if err := r.client.Booking.Query().
		Where(booking.StatusEQ(booking.StatusConfirmed)).
		GroupBy(booking.FieldEventID).
		Aggregate(ent.Sum(booking.FieldNumTickets)).
		Scan(ctx, &aggRows); err != nil {
		return nil, err
	}

	bookedByEvent := make(map[int]int, len(aggRows))
	for _, row := range aggRows {
		bookedByEvent[row.EventID] = row.Sum
	}

	events, err := r.client.Event.Query().
		Order(ent.Asc(event.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	stats := make([]model.EventTicketStatsResponse, 0, len(events))
	for _, ev := range events {
		stats = append(stats, model.EventTicketStatsResponse{
			EventID:          ev.ID,
			EventName:        ev.Name,
			TotalCapacity:    ev.TotalCapacity,
			AvailableTickets: ev.AvailableTickets,
			TotalBooked:      bookedByEvent[ev.ID],
		})
	}
	return stats, nil
}

func (r *entEventRepository) paginateEvents(ctx context.Context, query *ent.EventQuery, page model.PaginationParams) ([]*ent.Event, int, error) {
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
