package model

import "time"

// APIErrorResponse is the standard JSON error payload returned by all endpoints.
type APIErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// PaginationParams holds normalized page and limit values.
type PaginationParams struct {
	Page  int
	Limit int
}

// Offset returns the SQL offset for the current page.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.Limit
}

// PaginatedResponse wraps a slice of items with pagination metadata.
type PaginatedResponse[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// --- Venue DTOs ---

type CreateVenueRequest struct {
	Name        string `json:"name" binding:"required"`
	Address     string `json:"address" binding:"required"`
	MaxCapacity int    `json:"max_capacity" binding:"required,gt=0"`
}

type UpdateVenueRequest struct {
	Name        *string `json:"name"`
	Address     *string `json:"address"`
	MaxCapacity *int    `json:"max_capacity"`
}

type VenueResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	MaxCapacity int       `json:"max_capacity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// --- Event DTOs ---

type CreateEventRequest struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	EventDate     string `json:"event_date" binding:"required"`
	StartTime     string `json:"start_time" binding:"required"`
	EndTime       string `json:"end_time" binding:"required"`
	VenueID       int    `json:"venue_id" binding:"required,gt=0"`
	TotalCapacity int    `json:"total_capacity" binding:"required,gt=0"`
	Status        string `json:"status"`
}

type UpdateEventRequest struct {
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	EventDate     *string `json:"event_date"`
	StartTime     *string `json:"start_time"`
	EndTime       *string `json:"end_time"`
	VenueID       *int    `json:"venue_id"`
	TotalCapacity *int    `json:"total_capacity"`
	Status        *string `json:"status"`
}

type EventFilter struct {
	Search     string
	Date       *time.Time
	Status     string
	Pagination PaginationParams
}

type EventResponse struct {
	ID               int            `json:"id"`
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	EventDate        string         `json:"event_date"`
	StartTime        string         `json:"start_time"`
	EndTime          string         `json:"end_time"`
	VenueID          int            `json:"venue_id"`
	Venue            *VenueResponse `json:"venue,omitempty"`
	TotalCapacity    int            `json:"total_capacity"`
	AvailableTickets int            `json:"available_tickets"`
	Status           string         `json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type EventTicketStatsResponse struct {
	EventID          int    `json:"event_id"`
	EventName        string `json:"event_name"`
	TotalCapacity    int    `json:"total_capacity"`
	AvailableTickets int    `json:"available_tickets"`
	TotalBooked      int    `json:"total_booked"`
}

// --- Attendee DTOs ---

type CreateAttendeeRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required"`
	Phone string `json:"phone" binding:"required"`
}

type UpdateAttendeeRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

type AttendeeResponse struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	RegisteredAt time.Time `json:"registered_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type TopBookerResponse struct {
	AttendeeID   int    `json:"attendee_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	TotalTickets int    `json:"total_tickets"`
}

// --- Booking DTOs ---

type CreateBookingRequest struct {
	AttendeeID int `json:"attendee_id" binding:"required,gt=0"`
	EventID    int `json:"event_id" binding:"required,gt=0"`
	NumTickets int `json:"num_tickets" binding:"required,gt=0"`
}

type BookingResponse struct {
	ID          int               `json:"id"`
	AttendeeID  int               `json:"attendee_id"`
	EventID     int               `json:"event_id"`
	Attendee    *AttendeeResponse `json:"attendee,omitempty"`
	Event       *EventResponse    `json:"event,omitempty"`
	NumTickets  int               `json:"num_tickets"`
	BookingDate time.Time         `json:"booking_date"`
	Status      string            `json:"status"`
	UpdatedAt   time.Time         `json:"updated_at"`
}
