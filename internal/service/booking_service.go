package service

import (
	"context"

	"event-booking-system/ent"
	"event-booking-system/internal/model"
	"event-booking-system/internal/repository"
)

// BookingService defines business operations for ticket bookings and cancellations.
type BookingService interface {
	Create(ctx context.Context, req model.CreateBookingRequest) (model.BookingResponse, error)
	Cancel(ctx context.Context, id int) (model.BookingResponse, error)
	GetByID(ctx context.Context, id int) (model.BookingResponse, error)
	ListByEvent(ctx context.Context, eventID int, page model.PaginationParams) (model.PaginatedResponse[model.BookingResponse], error)
	ListByAttendee(ctx context.Context, attendeeID int, page model.PaginationParams) (model.PaginatedResponse[model.BookingResponse], error)
}

type bookingService struct {
	bookingRepo  repository.BookingRepository
	eventRepo    repository.EventRepository
	attendeeRepo repository.AttendeeRepository
}

// NewBookingService constructs a BookingService.
func NewBookingService(
	bookingRepo repository.BookingRepository,
	eventRepo repository.EventRepository,
	attendeeRepo repository.AttendeeRepository,
) BookingService {
	return &bookingService{
		bookingRepo:  bookingRepo,
		eventRepo:    eventRepo,
		attendeeRepo: attendeeRepo,
	}
}

func (s *bookingService) Create(ctx context.Context, req model.CreateBookingRequest) (model.BookingResponse, error) {
	if req.AttendeeID <= 0 {
		return model.BookingResponse{}, model.NewAppError(model.ErrValidation, "attendee_id must be greater than 0")
	}
	if req.EventID <= 0 {
		return model.BookingResponse{}, model.NewAppError(model.ErrValidation, "event_id must be greater than 0")
	}
	if req.NumTickets <= 0 {
		return model.BookingResponse{}, model.NewAppError(model.ErrValidation, "num_tickets must be greater than 0")
	}

	b, err := s.bookingRepo.CreateBookingTx(ctx, req.AttendeeID, req.EventID, req.NumTickets)
	if err != nil {
		return model.BookingResponse{}, err
	}
	return toBookingResponse(b), nil
}

func (s *bookingService) Cancel(ctx context.Context, id int) (model.BookingResponse, error) {
	if err := requirePositiveID(id, "booking_id"); err != nil {
		return model.BookingResponse{}, err
	}
	b, err := s.bookingRepo.CancelBookingTx(ctx, id)
	if err != nil {
		return model.BookingResponse{}, err
	}
	return toBookingResponse(b), nil
}

func (s *bookingService) GetByID(ctx context.Context, id int) (model.BookingResponse, error) {
	if err := requirePositiveID(id, "booking_id"); err != nil {
		return model.BookingResponse{}, err
	}
	b, err := s.bookingRepo.GetByID(ctx, id)
	if err != nil {
		return model.BookingResponse{}, err
	}
	return toBookingResponse(b), nil
}

func (s *bookingService) ListByEvent(ctx context.Context, eventID int, page model.PaginationParams) (model.PaginatedResponse[model.BookingResponse], error) {
	if err := requirePositiveID(eventID, "event_id"); err != nil {
		return model.PaginatedResponse[model.BookingResponse]{}, err
	}
	if _, err := s.eventRepo.GetByID(ctx, eventID); err != nil {
		return model.PaginatedResponse[model.BookingResponse]{}, err
	}
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.bookingRepo.ListByEvent(ctx, eventID, page)
	if err != nil {
		return model.PaginatedResponse[model.BookingResponse]{}, err
	}
	return mapBookingsPage(items, page, total), nil
}

func (s *bookingService) ListByAttendee(ctx context.Context, attendeeID int, page model.PaginationParams) (model.PaginatedResponse[model.BookingResponse], error) {
	if err := requirePositiveID(attendeeID, "attendee_id"); err != nil {
		return model.PaginatedResponse[model.BookingResponse]{}, err
	}
	if _, err := s.attendeeRepo.GetByID(ctx, attendeeID); err != nil {
		return model.PaginatedResponse[model.BookingResponse]{}, err
	}
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.bookingRepo.ListByAttendee(ctx, attendeeID, page)
	if err != nil {
		return model.PaginatedResponse[model.BookingResponse]{}, err
	}
	return mapBookingsPage(items, page, total), nil
}

func mapBookingsPage(items []*ent.Booking, page model.PaginationParams, total int) model.PaginatedResponse[model.BookingResponse] {
	res := make([]model.BookingResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toBookingResponse(item))
	}
	return buildPaginatedResponse(res, page, total)
}
