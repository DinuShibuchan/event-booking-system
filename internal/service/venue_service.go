package service

import (
	"context"
	"strings"

	"event-booking-system/internal/model"
	"event-booking-system/internal/repository"
)

// VenueService defines business operations for managing venues.
type VenueService interface {
	Create(ctx context.Context, req model.CreateVenueRequest) (model.VenueResponse, error)
	GetByID(ctx context.Context, id int) (model.VenueResponse, error)
	List(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.VenueResponse], error)
	Update(ctx context.Context, id int, req model.UpdateVenueRequest) (model.VenueResponse, error)
	Delete(ctx context.Context, id int) error
}

type venueService struct {
	repo repository.VenueRepository
}

// NewVenueService constructs a VenueService.
func NewVenueService(repo repository.VenueRepository) VenueService {
	return &venueService{repo: repo}
}

func (s *venueService) Create(ctx context.Context, req model.CreateVenueRequest) (model.VenueResponse, error) {
	name := strings.TrimSpace(req.Name)
	address := strings.TrimSpace(req.Address)
	if name == "" {
		return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "venue name is required")
	}
	if address == "" {
		return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "venue address is required")
	}
	if req.MaxCapacity <= 0 {
		return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "max_capacity must be greater than 0")
	}

	v, err := s.repo.Create(ctx, name, address, req.MaxCapacity)
	if err != nil {
		return model.VenueResponse{}, err
	}
	return toVenueResponse(v), nil
}

func (s *venueService) GetByID(ctx context.Context, id int) (model.VenueResponse, error) {
	if err := requirePositiveID(id, "venue_id"); err != nil {
		return model.VenueResponse{}, err
	}
	v, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.VenueResponse{}, err
	}
	return toVenueResponse(v), nil
}

func (s *venueService) List(ctx context.Context, page model.PaginationParams) (model.PaginatedResponse[model.VenueResponse], error) {
	page = NormalizePagination(page.Page, page.Limit)
	items, total, err := s.repo.List(ctx, page)
	if err != nil {
		return model.PaginatedResponse[model.VenueResponse]{}, err
	}

	res := make([]model.VenueResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toVenueResponse(item))
	}
	return buildPaginatedResponse(res, page, total), nil
}

func (s *venueService) Update(ctx context.Context, id int, req model.UpdateVenueRequest) (model.VenueResponse, error) {
	if err := requirePositiveID(id, "venue_id"); err != nil {
		return model.VenueResponse{}, err
	}
	if req.Name == nil && req.Address == nil && req.MaxCapacity == nil {
		return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "at least one field must be provided for update")
	}
	var namePtr, addrPtr *string
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "venue name cannot be empty")
		}
		namePtr = &trimmed
	}
	if req.Address != nil {
		trimmed := strings.TrimSpace(*req.Address)
		if trimmed == "" {
			return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "venue address cannot be empty")
		}
		addrPtr = &trimmed
	}
	if req.MaxCapacity != nil && *req.MaxCapacity <= 0 {
		return model.VenueResponse{}, model.NewAppError(model.ErrValidation, "max_capacity must be greater than 0")
	}

	v, err := s.repo.Update(ctx, id, namePtr, addrPtr, req.MaxCapacity)
	if err != nil {
		return model.VenueResponse{}, err
	}
	return toVenueResponse(v), nil
}

func (s *venueService) Delete(ctx context.Context, id int) error {
	if err := requirePositiveID(id, "venue_id"); err != nil {
		return err
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	hasEvents, err := s.repo.HasEvents(ctx, id)
	if err != nil {
		return err
	}
	if hasEvents {
		return model.NewAppError(model.ErrConflict, "cannot delete venue %d while events reference it", id)
	}
	return s.repo.Delete(ctx, id)
}
