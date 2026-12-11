package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"event-booking-system/ent"
	"event-booking-system/internal/model"
	"event-booking-system/internal/repository"
)

var validEventStatuses = map[string]bool{
	"upcoming":  true,
	"ongoing":   true,
	"completed": true,
	"cancelled": true,
}

// EventService defines business operations for managing events and event queries.
type EventService interface {
	Create(ctx context.Context, req model.CreateEventRequest) (model.EventResponse, error)
	GetByID(ctx context.Context, id int) (model.EventResponse, error)
	List(ctx context.Context, filter model.EventFilter) (model.PaginatedResponse[model.EventResponse], error)
	Update(ctx context.Context, id int, req model.UpdateEventRequest) (model.EventResponse, error)
	Delete(ctx context.Context, id int) error
	ListUpcoming(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.EventResponse], error)
	ListAvailable(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.EventResponse], error)
	ListFullCapacity(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.EventResponse], error)
	GetTicketStatsPerEvent(ctx context.Context) ([]model.EventTicketStatsResponse, error)
}

type eventService struct {
	eventRepo repository.EventRepository
	venueRepo repository.VenueRepository
	nowFunc   func() time.Time
}

// NewEventService constructs an EventService.
func NewEventService(eventRepo repository.EventRepository, venueRepo repository.VenueRepository) EventService {
	return &eventService{
		eventRepo: eventRepo,
		venueRepo: venueRepo,
		nowFunc:   time.Now,
	}
}

func (s *eventService) Create(ctx context.Context, req model.CreateEventRequest) (model.EventResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.EventResponse{}, model.NewAppError(model.ErrValidation, "event name is required")
	}

	eventDate, err := parseDateYYYYMMDD(req.EventDate)
	if err != nil {
		return model.EventResponse{}, err
	}
	now := s.nowFunc().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if eventDate.Before(today) {
		return model.EventResponse{}, model.NewAppError(model.ErrValidation, "event_date (%s) cannot be in the past", req.EventDate)
	}

	startTime := strings.TrimSpace(req.StartTime)
	endTime := strings.TrimSpace(req.EndTime)
	if err := validateTimeRange(startTime, endTime); err != nil {
		return model.EventResponse{}, err
	}

	if req.TotalCapacity <= 0 {
		return model.EventResponse{}, model.NewAppError(model.ErrValidation, "total_capacity must be greater than 0")
	}

	status := strings.TrimSpace(strings.ToLower(req.Status))
	if status == "" {
		status = "upcoming"
	}
	if !validEventStatuses[status] {
		return model.EventResponse{}, model.NewAppError(model.ErrValidation, "invalid event status %q", req.Status)
	}

	venue, err := s.venueRepo.GetByID(ctx, req.VenueID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return model.EventResponse{}, model.NewAppError(model.ErrInvalidReference, "venue %d not found", req.VenueID)
		}
		return model.EventResponse{}, err
	}

	if req.TotalCapacity > venue.MaxCapacity {
		return model.EventResponse{}, model.NewAppError(
			model.ErrValidation,
			"event total_capacity (%d) exceeds venue max_capacity (%d)",
			req.TotalCapacity,
			venue.MaxCapacity,
		)
	}

	ev, err := s.eventRepo.Create(ctx, repository.EventCreateParams{
		Name:          name,
		Description:   strings.TrimSpace(req.Description),
		EventDate:     eventDate,
		StartTime:     startTime,
		EndTime:       endTime,
		VenueID:       req.VenueID,
		TotalCapacity: req.TotalCapacity,
		Status:        status,
	})
	if err != nil {
		return model.EventResponse{}, err
	}
	return toEventResponse(ev), nil
}

func (s *eventService) GetByID(ctx context.Context, id int) (model.EventResponse, error) {
	if err := requirePositiveID(id, "event_id"); err != nil {
		return model.EventResponse{}, err
	}
	ev, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		return model.EventResponse{}, err
	}
	return toEventResponse(ev), nil
}

func (s *eventService) List(ctx context.Context, filter model.EventFilter) (model.PaginatedResponse[model.EventResponse], error) {
	filter.Pagination = NormalizePagination(filter.Pagination.Page, filter.Pagination.Limit)
	filter.Search = strings.TrimSpace(filter.Search)
	if filter.Status != "" {
		filter.Status = strings.TrimSpace(strings.ToLower(filter.Status))
		if !validEventStatuses[filter.Status] {
			return model.PaginatedResponse[model.EventResponse]{}, model.NewAppError(model.ErrValidation, "invalid status filter %q", filter.Status)
		}
	}

	items, total, err := s.eventRepo.List(ctx, filter)
	if err != nil {
		return model.PaginatedResponse[model.EventResponse]{}, err
	}
	return mapEventsPage(items, filter.Pagination, total), nil
}

func (s *eventService) Update(ctx context.Context, id int, req model.UpdateEventRequest) (model.EventResponse, error) {
	if err := requirePositiveID(id, "event_id"); err != nil {
		return model.EventResponse{}, err
	}
	if req.Name == nil && req.Description == nil && req.EventDate == nil &&
		req.StartTime == nil && req.EndTime == nil && req.VenueID == nil &&
		req.TotalCapacity == nil && req.Status == nil {
		return model.EventResponse{}, model.NewAppError(model.ErrValidation, "at least one field must be provided for update")
	}

	existing, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		return model.EventResponse{}, err
	}

	var params repository.EventUpdateParams
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return model.EventResponse{}, model.NewAppError(model.ErrValidation, "event name cannot be empty")
		}
		params.Name = &trimmed
	}
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		params.Description = &trimmed
	}
	if req.EventDate != nil {
		parsed, err := parseDateYYYYMMDD(*req.EventDate)
		if err != nil {
			return model.EventResponse{}, err
		}
		now := s.nowFunc().UTC()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		if parsed.Before(today) {
			return model.EventResponse{}, model.NewAppError(model.ErrValidation, "event_date (%s) cannot be in the past", *req.EventDate)
		}
		params.EventDate = &parsed
	}

	effectiveStart := existing.StartTime
	effectiveEnd := existing.EndTime
	if req.StartTime != nil {
		trimmed := strings.TrimSpace(*req.StartTime)
		effectiveStart = trimmed
		params.StartTime = &trimmed
	}
	if req.EndTime != nil {
		trimmed := strings.TrimSpace(*req.EndTime)
		effectiveEnd = trimmed
		params.EndTime = &trimmed
	}
	if req.StartTime != nil || req.EndTime != nil {
		if err := validateTimeRange(effectiveStart, effectiveEnd); err != nil {
			return model.EventResponse{}, err
		}
	}

	targetVenueID := existing.VenueID
	if req.VenueID != nil {
		targetVenueID = *req.VenueID
		params.VenueID = req.VenueID
	}

	venue, err := s.venueRepo.GetByID(ctx, targetVenueID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return model.EventResponse{}, model.NewAppError(model.ErrInvalidReference, "venue %d not found", targetVenueID)
		}
		return model.EventResponse{}, err
	}

	effectiveCapacity := existing.TotalCapacity
	if req.TotalCapacity != nil {
		if *req.TotalCapacity <= 0 {
			return model.EventResponse{}, model.NewAppError(model.ErrValidation, "total_capacity must be greater than 0")
		}
		effectiveCapacity = *req.TotalCapacity
		booked := existing.TotalCapacity - existing.AvailableTickets
		if effectiveCapacity < booked {
			return model.EventResponse{}, model.NewAppError(
				model.ErrValidation,
				"cannot reduce total_capacity (%d) below already booked tickets (%d)",
				effectiveCapacity,
				booked,
			)
		}
		newAvailable := effectiveCapacity - booked
		params.TotalCapacity = &effectiveCapacity
		params.AvailableTickets = &newAvailable
	}

	if effectiveCapacity > venue.MaxCapacity {
		return model.EventResponse{}, model.NewAppError(
			model.ErrValidation,
			"event total_capacity (%d) exceeds venue max_capacity (%d)",
			effectiveCapacity,
			venue.MaxCapacity,
		)
	}

	if req.Status != nil {
		st := strings.TrimSpace(strings.ToLower(*req.Status))
		if !validEventStatuses[st] {
			return model.EventResponse{}, model.NewAppError(model.ErrValidation, "invalid event status %q", *req.Status)
		}
		params.Status = &st
	}

	updated, err := s.eventRepo.Update(ctx, id, params)
	if err != nil {
		return model.EventResponse{}, err
	}
	return toEventResponse(updated), nil
}

func (s *eventService) Delete(ctx context.Context, id int) error {
	if err := requirePositiveID(id, "event_id"); err != nil {
		return err
	}
	if _, err := s.eventRepo.GetByID(ctx, id); err != nil {
		return err
	}
	hasBooked, err := s.eventRepo.HasConfirmedBookings(ctx, id)
	if err != nil {
		return err
	}
	if hasBooked {
		return model.NewAppError(model.ErrConflict, "cannot delete event %d with confirmed bookings", id)
	}
	return s.eventRepo.Delete(ctx, id)
}

func (s *eventService) ListUpcoming(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.EventResponse], error) {
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.eventRepo.ListUpcoming(ctx, s.nowFunc().UTC(), page)
	if err != nil {
		return model.PaginatedResponse[model.EventResponse]{}, err
	}
	return mapEventsPage(items, page, total), nil
}

func (s *eventService) ListAvailable(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.EventResponse], error) {
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.eventRepo.ListAvailable(ctx, page)
	if err != nil {
		return model.PaginatedResponse[model.EventResponse]{}, err
	}
	return mapEventsPage(items, page, total), nil
}

func (s *eventService) ListFullCapacity(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.EventResponse], error) {
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.eventRepo.ListFullCapacity(ctx, page)
	if err != nil {
		return model.PaginatedResponse[model.EventResponse]{}, err
	}
	return mapEventsPage(items, page, total), nil
}

func (s *eventService) GetTicketStatsPerEvent(ctx context.Context) ([]model.EventTicketStatsResponse, error) {
	return s.eventRepo.GetTicketStatsPerEvent(ctx)
}

func mapEventsPage(items []*ent.Event, page model.PaginationParams, total int) model.PaginatedResponse[model.EventResponse] {
	res := make([]model.EventResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toEventResponse(item))
	}
	return buildPaginatedResponse(res, page, total)
}
