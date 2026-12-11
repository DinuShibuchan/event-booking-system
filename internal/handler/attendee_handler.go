package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking-system/internal/model"
	"event-booking-system/internal/service"
)

// AttendeeHandler handles HTTP requests for attendee management.
type AttendeeHandler struct {
	svc        service.AttendeeService
	bookingSvc service.BookingService
}

// NewAttendeeHandler constructs an AttendeeHandler.
func NewAttendeeHandler(svc service.AttendeeService, bookingSvc service.BookingService) *AttendeeHandler {
	return &AttendeeHandler{svc: svc, bookingSvc: bookingSvc}
}

func (h *AttendeeHandler) Create(c *gin.Context) {
	var req model.CreateAttendeeRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *AttendeeHandler) List(c *gin.Context) {
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}
	res, err := h.svc.List(c.Request.Context(), page)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AttendeeHandler) GetByID(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	res, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AttendeeHandler) Update(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req model.UpdateAttendeeRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AttendeeHandler) ListBookings(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}
	res, err := h.bookingSvc.ListByAttendee(c.Request.Context(), id, page)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AttendeeHandler) GetTopBookers(c *gin.Context) {
	res, err := h.svc.GetTopBookers(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}
