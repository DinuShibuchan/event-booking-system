package repository

import (
	"context"

	"event-booking-system/ent"
	"event-booking-system/ent/event"
	"event-booking-system/ent/venue"
	"event-booking-system/internal/model"
)

type entVenueRepository struct {
	client *ent.Client
}

// NewEntVenueRepository creates an Ent-backed VenueRepository.
func NewEntVenueRepository(client *ent.Client) VenueRepository {
	return &entVenueRepository{client: client}
}

func (r *entVenueRepository) Create(ctx context.Context, name, address string, maxCapacity int) (*ent.Venue, error) {
	return r.client.Venue.Create().
		SetName(name).
		SetAddress(address).
		SetMaxCapacity(maxCapacity).
		Save(ctx)
}

func (r *entVenueRepository) GetByID(ctx context.Context, id int) (*ent.Venue, error) {
	v, err := r.client.Venue.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "venue %d not found", id)
	}
	return v, err
}

func (r *entVenueRepository) List(ctx context.Context, page model.PaginationParams) ([]*ent.Venue, int, error) {
	query := r.client.Venue.Query().Order(ent.Asc(venue.FieldID))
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

func (r *entVenueRepository) Update(ctx context.Context, id int, name, address *string, maxCapacity *int) (*ent.Venue, error) {
	upd := r.client.Venue.UpdateOneID(id)
	if name != nil {
		upd.SetName(*name)
	}
	if address != nil {
		upd.SetAddress(*address)
	}
	if maxCapacity != nil {
		upd.SetMaxCapacity(*maxCapacity)
	}

	v, err := upd.Save(ctx)
	if ent.IsNotFound(err) {
		return nil, model.NewAppError(model.ErrNotFound, "venue %d not found", id)
	}
	return v, err
}

func (r *entVenueRepository) Delete(ctx context.Context, id int) error {
	err := r.client.Venue.DeleteOneID(id).Exec(ctx)
	if ent.IsNotFound(err) {
		return model.NewAppError(model.ErrNotFound, "venue %d not found", id)
	}
	return err
}

func (r *entVenueRepository) HasEvents(ctx context.Context, id int) (bool, error) {
	return r.client.Event.Query().
		Where(event.VenueID(id)).
		Exist(ctx)
}
