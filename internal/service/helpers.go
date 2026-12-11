package service

import (
	"math"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"event-booking-system/ent"
	"event-booking-system/internal/model"
)

var timePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func requirePositiveID(id int, field string) error {
	if id <= 0 {
		return model.NewAppError(model.ErrValidation, "%s must be greater than 0", field)
	}
	return nil
}

// NormalizePagination clamps page and limit to safe defaults.
func NormalizePagination(page, limit int) model.PaginationParams {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return model.PaginationParams{Page: page, Limit: limit}
}

func buildPaginatedResponse[T any](items []T, page model.PaginationParams, total int) model.PaginatedResponse[T] {
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(page.Limit)))
	}
	if items == nil {
		items = []T{}
	}
	return model.PaginatedResponse[T]{
		Data:       items,
		Page:       page.Page,
		Limit:      page.Limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

func parseDateYYYYMMDD(raw string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, model.NewAppError(model.ErrValidation, "invalid date %q: expected YYYY-MM-DD", raw)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
}

func validateTimeRange(startTime, endTime string) error {
	if !timePattern.MatchString(startTime) {
		return model.NewAppError(model.ErrValidation, "invalid start_time %q: expected HH:MM (24-hour)", startTime)
	}
	if !timePattern.MatchString(endTime) {
		return model.NewAppError(model.ErrValidation, "invalid end_time %q: expected HH:MM (24-hour)", endTime)
	}
	if startTime >= endTime {
		return model.NewAppError(model.ErrValidation, "end_time (%s) must be after start_time (%s)", endTime, startTime)
	}
	return nil
}

func validateAndNormalizeEmail(raw string) (string, error) {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return "", model.NewAppError(model.ErrValidation, "email is required")
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "", model.NewAppError(model.ErrValidation, "invalid email address %q", raw)
	}
	parts := strings.Split(trimmed, "@")
	if len(parts) != 2 || !strings.Contains(parts[1], ".") {
		return "", model.NewAppError(model.ErrValidation, "invalid email domain in %q", raw)
	}
	return trimmed, nil
}

func toVenueResponse(v *ent.Venue) model.VenueResponse {
	return model.VenueResponse{
		ID:          v.ID,
		Name:        v.Name,
		Address:     v.Address,
		MaxCapacity: v.MaxCapacity,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}
}

func toEventResponse(ev *ent.Event) model.EventResponse {
	resp := model.EventResponse{
		ID:               ev.ID,
		Name:             ev.Name,
		Description:      ev.Description,
		EventDate:        ev.EventDate.UTC().Format("2006-01-02"),
		StartTime:        ev.StartTime,
		EndTime:          ev.EndTime,
		VenueID:          ev.VenueID,
		TotalCapacity:    ev.TotalCapacity,
		AvailableTickets: ev.AvailableTickets,
		Status:           string(ev.Status),
		CreatedAt:        ev.CreatedAt,
		UpdatedAt:        ev.UpdatedAt,
	}
	if ev.Edges.Venue != nil {
		v := toVenueResponse(ev.Edges.Venue)
		resp.Venue = &v
	}
	return resp
}

func toAttendeeResponse(a *ent.Attendee) model.AttendeeResponse {
	return model.AttendeeResponse{
		ID:           a.ID,
		Name:         a.Name,
		Email:        a.Email,
		Phone:        a.Phone,
		RegisteredAt: a.RegisteredAt,
		UpdatedAt:    a.UpdatedAt,
	}
}

func toBookingResponse(b *ent.Booking) model.BookingResponse {
	resp := model.BookingResponse{
		ID:          b.ID,
		AttendeeID:  b.AttendeeID,
		EventID:     b.EventID,
		NumTickets:  b.NumTickets,
		BookingDate: b.BookingDate,
		Status:      string(b.Status),
		UpdatedAt:   b.UpdatedAt,
	}
	if b.Edges.Attendee != nil {
		a := toAttendeeResponse(b.Edges.Attendee)
		resp.Attendee = &a
	}
	if b.Edges.Event != nil {
		ev := toEventResponse(b.Edges.Event)
		resp.Event = &ev
	}
	return resp
}
