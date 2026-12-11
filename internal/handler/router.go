package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter wires all API routes onto a Gin engine.
func NewRouter(
	venueHandler *VenueHandler,
	eventHandler *EventHandler,
	attendeeHandler *AttendeeHandler,
	bookingHandler *BookingHandler,
) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		venues := v1.Group("/venues")
		{
			venues.POST("", venueHandler.Create)
			venues.GET("", venueHandler.List)
			venues.GET("/:id", venueHandler.GetByID)
			venues.PUT("/:id", venueHandler.Update)
			venues.DELETE("/:id", venueHandler.Delete)
		}

		events := v1.Group("/events")
		{
			events.POST("", eventHandler.Create)
			events.GET("", eventHandler.List)
			events.GET("/upcoming", eventHandler.ListUpcoming)
			events.GET("/available", eventHandler.ListAvailable)
			events.GET("/full-capacity", eventHandler.ListFullCapacity)
			events.GET("/stats/tickets-booked", eventHandler.GetTicketStats)
			events.GET("/:id", eventHandler.GetByID)
			events.PUT("/:id", eventHandler.Update)
			events.DELETE("/:id", eventHandler.Delete)
			events.GET("/:id/bookings", eventHandler.ListBookings)
		}

		attendees := v1.Group("/attendees")
		{
			attendees.POST("", attendeeHandler.Create)
			attendees.GET("", attendeeHandler.List)
			attendees.GET("/top-bookers", attendeeHandler.GetTopBookers)
			attendees.GET("/:id", attendeeHandler.GetByID)
			attendees.PUT("/:id", attendeeHandler.Update)
			attendees.GET("/:id/bookings", attendeeHandler.ListBookings)
		}

		bookings := v1.Group("/bookings")
		{
			bookings.POST("", bookingHandler.Create)
			bookings.GET("/:id", bookingHandler.GetByID)
			bookings.PATCH("/:id/cancel", bookingHandler.Cancel)
		}
	}

	return r
}
