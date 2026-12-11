package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"event-booking-system/internal/model"
	"event-booking-system/internal/service"
)

// EventHandler handles HTTP requests for events and event queries.
type EventHandler struct {
	svc        service.EventService
	bookingSvc service.BookingService
}

// NewEventHandler constructs an EventHandler.
func NewEventHandler(svc service.EventService, bookingSvc service.BookingService) *EventHandler {
	return &EventHandler{svc: svc, bookingSvc: bookingSvc}
}

func (h *EventHandler) Create(c *gin.Context) {
	var req model.CreateEventRequest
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

func (h *EventHandler) List(c *gin.Context) {
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}

	var datePtr *time.Time
	if rawDate := c.Query("date"); rawDate != "" {
		parsed, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.APIErrorResponse{
				Error:   "invalid query parameter",
				Details: "date must be in YYYY-MM-DD format",
			})
			return
		}
		datePtr = &parsed
	}

	filter := model.EventFilter{
		Search:     c.Query("search"),
		Date:       datePtr,
		Status:     c.Query("status"),
		Pagination: page,
	}

	res, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EventHandler) GetByID(c *gin.Context) {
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

func (h *EventHandler) Update(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req model.UpdateEventRequest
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

func (h *EventHandler) Delete(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *EventHandler) ListUpcoming(c *gin.Context) {
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}
	res, err := h.svc.ListUpcoming(c.Request.Context(), page)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EventHandler) ListAvailable(c *gin.Context) {
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}
	res, err := h.svc.ListAvailable(c.Request.Context(), page)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EventHandler) ListFullCapacity(c *gin.Context) {
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}
	res, err := h.svc.ListFullCapacity(c.Request.Context(), page)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EventHandler) GetTicketStats(c *gin.Context) {
	res, err := h.svc.GetTicketStatsPerEvent(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *EventHandler) ListBookings(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	page, ok := parsePaginationQuery(c)
	if !ok {
		return
	}
	res, err := h.bookingSvc.ListByEvent(c.Request.Context(), id, page)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
