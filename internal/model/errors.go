package model

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound            = errors.New("resource not found")
	ErrValidation          = errors.New("validation failed")
	ErrConflict            = errors.New("resource conflict")
	ErrInvalidReference    = errors.New("invalid foreign reference")
	ErrInsufficientTickets = errors.New("insufficient tickets available")
	ErrAlreadyCancelled    = errors.New("booking is already cancelled")
	ErrEventNotBookable    = errors.New("event is not open for booking")
)

// AppError represents a structured domain error mapped to an HTTP response by handlers.
type AppError struct {
	Kind    error
	Message string
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Kind.Error()
}

func (e *AppError) Unwrap() error {
	return e.Kind
}

// NewAppError constructs a domain error wrapping one of the sentinel error kinds.
func NewAppError(kind error, format string, args ...any) error {
	return &AppError{
		Kind:    kind,
		Message: fmt.Sprintf(format, args...),
	}
}
