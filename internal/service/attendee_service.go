package service

import (
	"context"
	"errors"
	"strings"

	"event-booking-system/internal/model"
	"event-booking-system/internal/repository"
)

// AttendeeService defines business operations for managing attendees.
type AttendeeService interface {
	Create(ctx context.Context, req model.CreateAttendeeRequest) (model.AttendeeResponse, error)
	GetByID(ctx context.Context, id int) (model.AttendeeResponse, error)
	List(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.AttendeeResponse], error)
	Update(ctx context.Context, id int, req model.UpdateAttendeeRequest) (model.AttendeeResponse, error)
	GetTopBookers(ctx context.Context) ([]model.TopBookerResponse, error)
}

type attendeeService struct {
	repo repository.AttendeeRepository
}

// NewAttendeeService constructs an AttendeeService.
func NewAttendeeService(repo repository.AttendeeRepository) AttendeeService {
	return &attendeeService{repo: repo}
}

func (s *attendeeService) Create(ctx context.Context, req model.CreateAttendeeRequest) (model.AttendeeResponse, error) {
	name := strings.TrimSpace(req.Name)
	phone := strings.TrimSpace(req.Phone)
	if name == "" {
		return model.AttendeeResponse{}, model.NewAppError(model.ErrValidation, "attendee name is required")
	}
	if phone == "" {
		return model.AttendeeResponse{}, model.NewAppError(model.ErrValidation, "attendee phone is required")
	}

	email, err := validateAndNormalizeEmail(req.Email)
	if err != nil {
		return model.AttendeeResponse{}, err
	}

	if existing, err := s.repo.GetByEmail(ctx, email); err == nil && existing != nil {
		return model.AttendeeResponse{}, model.NewAppError(model.ErrConflict, "attendee with email %q already exists", email)
	} else if err != nil && !errors.Is(err, model.ErrNotFound) {
		return model.AttendeeResponse{}, err
	}

	a, err := s.repo.Create(ctx, name, email, phone)
	if err != nil {
		return model.AttendeeResponse{}, err
	}
	return toAttendeeResponse(a), nil
}

func (s *attendeeService) GetByID(ctx context.Context, id int) (model.AttendeeResponse, error) {
	if err := requirePositiveID(id, "attendee_id"); err != nil {
		return model.AttendeeResponse{}, err
	}
	a, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.AttendeeResponse{}, err
	}
	return toAttendeeResponse(a), nil
}

func (s *attendeeService) List(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.AttendeeResponse], error) {
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.repo.List(ctx, page)
	if err != nil {
		return model.PaginatedResponse[model.AttendeeResponse]{}, err
	}

	res := make([]model.AttendeeResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toAttendeeResponse(item))
	}
	return buildPaginatedResponse(res, page, total), nil
}

func (s *attendeeService) Update(ctx context.Context, id int, req model.UpdateAttendeeRequest) (model.AttendeeResponse, error) {
	if err := requirePositiveID(id, "attendee_id"); err != nil {
		return model.AttendeeResponse{}, err
	}
	if req.Name == nil && req.Email == nil && req.Phone == nil {
		return model.AttendeeResponse{}, model.NewAppError(model.ErrValidation, "at least one field must be provided for update")
	}
	var namePtr, emailPtr, phonePtr *string

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return model.AttendeeResponse{}, model.NewAppError(model.ErrValidation, "attendee name cannot be empty")
		}
		namePtr = &trimmed
	}
	if req.Phone != nil {
		trimmed := strings.TrimSpace(*req.Phone)
		if trimmed == "" {
			return model.AttendeeResponse{}, model.NewAppError(model.ErrValidation, "attendee phone cannot be empty")
		}
		phonePtr = &trimmed
	}
	if req.Email != nil {
		normalized, err := validateAndNormalizeEmail(*req.Email)
		if err != nil {
			return model.AttendeeResponse{}, err
		}
		emailPtr = &normalized
	}

	a, err := s.repo.Update(ctx, id, namePtr, emailPtr, phonePtr)
	if err != nil {
		return model.AttendeeResponse{}, err
	}
	return toAttendeeResponse(a), nil
}

func (s *attendeeService) GetTopBookers(ctx context.Context) ([]model.TopBookerResponse, error) {
	return s.repo.GetTopBookers(ctx)
}
