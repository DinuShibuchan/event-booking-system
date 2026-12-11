package repository

import (
	"context"

	"event-booking-system/ent"
	"event-booking-system/ent/attendee"
	"event-booking-system/ent/booking"
	"event-booking-system/internal/model"
)

type entAttendeeRepository struct {
	client *ent.Client
}

// NewEntAttendeeRepository creates an Ent-backed AttendeeRepository.
func NewEntAttendeeRepository(client *ent.Client) AttendeeRepository {
	return &entAttendeeRepository{client: client}
}

func (r *entAttendeeRepository) Create(ctx context.Context, name, email, phone string) (*ent.Attendee, error) {
	a, err := r.client.Attendee.Create().
		SetName(name).
		SetEmail(email).
		SetPhone(phone).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return nil, model.NewAppError(model.ErrConflict, "attendee with email %q already exists", email)
	}
	return a, err
}

func (r *entAttendeeRepository) GetByID(ctx context.Context, id int) (*ent.Attendee, error) {
	a, err := r.client.Attendee.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "attendee %d not found", id)
	}
	return a, err
}

func (r *entAttendeeRepository) GetByEmail(ctx context.Context, email string) (*ent.Attendee, error) {
	a, err := r.client.Attendee.Query().
		Where(attendee.EmailEQ(email)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "attendee with email %q not found", email)
	}
	return a, err
}

func (r *entAttendeeRepository) List(ctx context.Context, page model.PaginationParams) ([]*ent.Attendee, int, error) {
	query := r.client.Attendee.Query().Order(ent.Asc(attendee.FieldID))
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

func (r *entAttendeeRepository) Update(ctx context.Context, id int, name, email, phone *string) (*ent.Attendee, error) {
	upd := r.client.Attendee.UpdateOneID(id)
	if name != nil {
		upd.SetName(*name)
	}
	if email != nil {
		upd.SetEmail(*email)
	}
	if phone != nil {
		upd.SetPhone(*phone)
	}

	a, err := upd.Save(ctx)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "attendee %d not found", id)
	}
	if ent.IsConstraintError(err) {
		return nil, model.NewAppError(model.ErrConflict, "email is already registered to another attendee")
	}
	return a, err
}

func (r *entAttendeeRepository) GetTopBookers(ctx context.Context) ([]model.TopBookerResponse, error) {
	var aggRows []struct {
		AttendeeID int `json:"attendee_id"`
		Sum        int `json:"sum"`
	}
	if err := r.client.Booking.Query().
		Where(booking.StatusEQ(booking.StatusConfirmed)).
		GroupBy(booking.FieldAttendeeID).
		Aggregate(ent.Sum(booking.FieldNumTickets)).
		Scan(ctx, &aggRows); err != nil {
		return nil, err
	}

	maxTickets := 0
	for _, row := range aggRows {
		if row.Sum > maxTickets {
			maxTickets = row.Sum
		}
	}
	if maxTickets == 0 {
		return []model.TopBookerResponse{}, nil
	}

	topIDs := make([]int, 0)
	for _, row := range aggRows {
		if row.Sum == maxTickets {
			topIDs = append(topIDs, row.AttendeeID)
		}
	}

	attendees, err := r.client.Attendee.Query().
		Where(attendee.IDIn(topIDs...)).
		Order(ent.Asc(attendee.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	top := make([]model.TopBookerResponse, 0, len(attendees))
	for _, a := range attendees {
		top = append(top, model.TopBookerResponse{
			AttendeeID:   a.ID,
			Name:         a.Name,
			Email:        a.Email,
			TotalTickets: maxTickets,
		})
	}
	return top, nil
}
