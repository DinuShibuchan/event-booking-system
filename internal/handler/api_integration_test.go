package handler_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"

	"event-booking-system/ent"
	"event-booking-system/internal/handler"
	"event-booking-system/internal/model"
	"event-booking-system/internal/repository"
	"event-booking-system/internal/service"
)

func setupTestRouter(t *testing.T) (*gin.Engine, func()) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := sql.Open("sqlite", "file:testdb?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := ent.NewClient(ent.Driver(drv))

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	venueRepo := repository.NewEntVenueRepository(client)
	eventRepo := repository.NewEntEventRepository(client)
	attendeeRepo := repository.NewEntAttendeeRepository(client)
	bookingRepo := repository.NewEntBookingRepository(client)

	venueSvc := service.NewVenueService(venueRepo)
	eventSvc := service.NewEventService(eventRepo, venueRepo)
	attendeeSvc := service.NewAttendeeService(attendeeRepo)
	bookingSvc := service.NewBookingService(bookingRepo, eventRepo, attendeeRepo)

	router := handler.NewRouter(
		handler.NewVenueHandler(venueSvc),
		handler.NewEventHandler(eventSvc, bookingSvc),
		handler.NewAttendeeHandler(attendeeSvc, bookingSvc),
		handler.NewBookingHandler(bookingSvc),
	)

	cleanup := func() {
		_ = client.Close()
		_ = db.Close()
	}
	return router, cleanup
}

func doJSON(t *testing.T, router *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if raw, ok := body.(string); ok {
			buf.WriteString(raw)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestEndToEnd_EventBookingWorkflowAndQueries(t *testing.T) {
	router, cleanup := setupTestRouter(t)
	defer cleanup()

	futureDate1 := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")
	futureDate2 := time.Now().UTC().AddDate(0, 0, 20).Format("2006-01-02")

	// 1. Create Venue
	w := doJSON(t, router, http.MethodPost, "/api/v1/venues", map[string]any{
		"name":         "Grand Auditorium",
		"address":      "100 Main St",
		"max_capacity": 10,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create venue failed: %d %s", w.Code, w.Body.String())
	}
	var venue model.VenueResponse
	if err := json.Unmarshal(w.Body.Bytes(), &venue); err != nil {
		t.Fatalf("unmarshal venue: %v", err)
	}

	// 2. Create Event exceeding venue capacity -> 400
	w = doJSON(t, router, http.MethodPost, "/api/v1/events", map[string]any{
		"name":           "Too Large Event",
		"event_date":     futureDate1,
		"start_time":     "10:00",
		"end_time":       "12:00",
		"venue_id":       venue.ID,
		"total_capacity": 20,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for exceeding venue capacity, got %d", w.Code)
	}

	// 3. Create two valid Events
	w = doJSON(t, router, http.MethodPost, "/api/v1/events", map[string]any{
		"name":           "Go Summit",
		"description":    "Annual Go conference",
		"event_date":     futureDate1,
		"start_time":     "09:00",
		"end_time":       "17:00",
		"venue_id":       venue.ID,
		"total_capacity": 5,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create event 1 failed: %d %s", w.Code, w.Body.String())
	}
	var event1 model.EventResponse
	_ = json.Unmarshal(w.Body.Bytes(), &event1)

	w = doJSON(t, router, http.MethodPost, "/api/v1/events", map[string]any{
		"name":           "Postgres Workshop",
		"description":    "Deep dive into Postgres",
		"event_date":     futureDate2,
		"start_time":     "13:00",
		"end_time":       "16:00",
		"venue_id":       venue.ID,
		"total_capacity": 10,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create event 2 failed: %d %s", w.Code, w.Body.String())
	}
	var event2 model.EventResponse
	_ = json.Unmarshal(w.Body.Bytes(), &event2)

	// 4. Register two Attendees + verify duplicate email rejected
	w = doJSON(t, router, http.MethodPost, "/api/v1/attendees", map[string]any{
		"name":  "Alice",
		"email": "alice@example.com",
		"phone": "+1-555-0101",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create attendee 1 failed: %d %s", w.Code, w.Body.String())
	}
	var alice model.AttendeeResponse
	_ = json.Unmarshal(w.Body.Bytes(), &alice)

	w = doJSON(t, router, http.MethodPost, "/api/v1/attendees", map[string]any{
		"name":  "Alice Dup",
		"email": "ALICE@example.com",
		"phone": "+1-555-0102",
	})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d", w.Code)
	}

	w = doJSON(t, router, http.MethodPost, "/api/v1/attendees", map[string]any{
		"name":  "Bob",
		"email": "bob@example.com",
		"phone": "+1-555-0103",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create attendee 2 failed: %d %s", w.Code, w.Body.String())
	}
	var bob model.AttendeeResponse
	_ = json.Unmarshal(w.Body.Bytes(), &bob)

	// 5. Book tickets for Event 1 (capacity 5): Alice books 3, Bob books 2 -> Event 1 reaches full capacity
	w = doJSON(t, router, http.MethodPost, "/api/v1/bookings", map[string]any{
		"attendee_id": alice.ID,
		"event_id":    event1.ID,
		"num_tickets": 3,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("alice booking failed: %d %s", w.Code, w.Body.String())
	}
	var aliceBooking model.BookingResponse
	_ = json.Unmarshal(w.Body.Bytes(), &aliceBooking)

	w = doJSON(t, router, http.MethodPost, "/api/v1/bookings", map[string]any{
		"attendee_id": bob.ID,
		"event_id":    event1.ID,
		"num_tickets": 2,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("bob booking failed: %d %s", w.Code, w.Body.String())
	}

	// 6. Attempt overbooking on Event 1 -> 409 Conflict
	w = doJSON(t, router, http.MethodPost, "/api/v1/bookings", map[string]any{
		"attendee_id": alice.ID,
		"event_id":    event1.ID,
		"num_tickets": 1,
	})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for overbooking, got %d %s", w.Code, w.Body.String())
	}

	// 7. Required Query: Full capacity events -> should contain event1 only
	w = doJSON(t, router, http.MethodGet, "/api/v1/events/full-capacity", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("full-capacity query failed: %d", w.Code)
	}
	var fullPage model.PaginatedResponse[model.EventResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &fullPage)
	if fullPage.Total != 1 || fullPage.Data[0].ID != event1.ID {
		t.Fatalf("expected only event1 in full-capacity, got %+v", fullPage)
	}

	// 8. Required Query: Available events -> should contain event2 only
	w = doJSON(t, router, http.MethodGet, "/api/v1/events/available", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("available query failed: %d", w.Code)
	}
	var availPage model.PaginatedResponse[model.EventResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &availPage)
	if availPage.Total != 1 || availPage.Data[0].ID != event2.ID {
		t.Fatalf("expected only event2 in available, got %+v", availPage)
	}

	// 9. Required Query: Top bookers -> Alice (3 tickets) > Bob (2 tickets)
	w = doJSON(t, router, http.MethodGet, "/api/v1/attendees/top-bookers", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("top-bookers failed: %d", w.Code)
	}
	var topResp struct {
		Data []model.TopBookerResponse `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &topResp)
	if len(topResp.Data) != 1 || topResp.Data[0].AttendeeID != alice.ID || topResp.Data[0].TotalTickets != 3 {
		t.Fatalf("expected Alice as top booker with 3 tickets, got %+v", topResp.Data)
	}

	// 10. Cancel Alice's booking -> restores 3 tickets, double cancel returns 409
	w = doJSON(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/bookings/%d/cancel", aliceBooking.ID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("cancel booking failed: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/bookings/%d/cancel", aliceBooking.ID), nil)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 on double cancel, got %d", w.Code)
	}

	// Verify Event 1 available_tickets restored to 3
	w = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/events/%d", event1.ID), nil)
	var updatedEvent1 model.EventResponse
	_ = json.Unmarshal(w.Body.Bytes(), &updatedEvent1)
	if updatedEvent1.AvailableTickets != 3 {
		t.Fatalf("expected 3 available tickets after cancellation, got %d", updatedEvent1.AvailableTickets)
	}

	// 11. Search and Filter Events
	w = doJSON(t, router, http.MethodGet, "/api/v1/events?search=postgres&status=upcoming", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("search events failed: %d", w.Code)
	}
	var searchPage model.PaginatedResponse[model.EventResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &searchPage)
	if searchPage.Total != 1 || searchPage.Data[0].ID != event2.ID {
		t.Fatalf("expected event2 from search, got %+v", searchPage)
	}

	// 12. Required Query: Stats per event
	w = doJSON(t, router, http.MethodGet, "/api/v1/events/stats/tickets-booked", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("stats query failed: %d", w.Code)
	}
	var statsResp struct {
		Data []model.EventTicketStatsResponse `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &statsResp)
	if len(statsResp.Data) != 2 || statsResp.Data[0].TotalBooked != 2 {
		t.Fatalf("expected event1 total_booked=2 (after Alice cancelled), got %+v", statsResp.Data)
	}

	// 13. Required Queries: Upcoming events, bookings by event, bookings by attendee
	w = doJSON(t, router, http.MethodGet, "/api/v1/events/upcoming", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("upcoming events query failed: %d", w.Code)
	}
	var upcomingPage model.PaginatedResponse[model.EventResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &upcomingPage)
	if upcomingPage.Total != 2 {
		t.Fatalf("expected 2 upcoming events, got %d", upcomingPage.Total)
	}

	w = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/events/%d/bookings", event1.ID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("event bookings query failed: %d", w.Code)
	}
	var eventBookings model.PaginatedResponse[model.BookingResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &eventBookings)
	if eventBookings.Total != 2 {
		t.Fatalf("expected 2 bookings for event1, got %d", eventBookings.Total)
	}

	w = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/attendees/%d/bookings", alice.ID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("attendee bookings query failed: %d", w.Code)
	}
	var attendeeBookings model.PaginatedResponse[model.BookingResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &attendeeBookings)
	if attendeeBookings.Total != 1 || attendeeBookings.Data[0].Status != "cancelled" {
		t.Fatalf("expected 1 cancelled booking for Alice, got %+v", attendeeBookings)
	}
}

func TestAPI_ErrorHandling(t *testing.T) {
	router, cleanup := setupTestRouter(t)
	defer cleanup()

	// Empty body
	w := doJSON(t, router, http.MethodPost, "/api/v1/venues", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty body, got %d", w.Code)
	}

	// Malformed JSON
	w = doJSON(t, router, http.MethodPost, "/api/v1/venues", "{bad json")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed JSON, got %d", w.Code)
	}

	// Wrong data type
	w = doJSON(t, router, http.MethodPost, "/api/v1/venues", `{"name":"Hall","address":"1 St","max_capacity":"ten"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for wrong field type, got %d", w.Code)
	}

	// Invalid path ID
	w = doJSON(t, router, http.MethodGet, "/api/v1/events/abc", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-integer path ID, got %d", w.Code)
	}

	// Empty update payload {}
	w = doJSON(t, router, http.MethodPut, "/api/v1/venues/1", `{}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty update payload, got %d", w.Code)
	}
}

func TestAPI_CancelledEventAndTopBookersTie(t *testing.T) {
	router, cleanup := setupTestRouter(t)
	defer cleanup()

	futureDate := time.Now().UTC().AddDate(0, 0, 15).Format("2006-01-02")

	w := doJSON(t, router, http.MethodPost, "/api/v1/venues", map[string]any{
		"name": "Studio B", "address": "22 Oak Ave", "max_capacity": 50,
	})
	var venue model.VenueResponse
	_ = json.Unmarshal(w.Body.Bytes(), &venue)

	w = doJSON(t, router, http.MethodPost, "/api/v1/events", map[string]any{
		"name": "Active Event", "event_date": futureDate, "start_time": "10:00", "end_time": "12:00",
		"venue_id": venue.ID, "total_capacity": 20,
	})
	var activeEv model.EventResponse
	_ = json.Unmarshal(w.Body.Bytes(), &activeEv)

	w = doJSON(t, router, http.MethodPost, "/api/v1/events", map[string]any{
		"name": "Cancelled Event", "event_date": futureDate, "start_time": "14:00", "end_time": "16:00",
		"venue_id": venue.ID, "total_capacity": 20, "status": "cancelled",
	})
	var cancelledEv model.EventResponse
	_ = json.Unmarshal(w.Body.Bytes(), &cancelledEv)

	w = doJSON(t, router, http.MethodPost, "/api/v1/attendees", map[string]any{
		"name": "User One", "email": "one@example.com", "phone": "111",
	})
	var a1 model.AttendeeResponse
	_ = json.Unmarshal(w.Body.Bytes(), &a1)

	w = doJSON(t, router, http.MethodPost, "/api/v1/attendees", map[string]any{
		"name": "User Two", "email": "two@example.com", "phone": "222",
	})
	var a2 model.AttendeeResponse
	_ = json.Unmarshal(w.Body.Bytes(), &a2)

	// Booking on cancelled event must fail with 409 Conflict
	w = doJSON(t, router, http.MethodPost, "/api/v1/bookings", map[string]any{
		"attendee_id": a1.ID, "event_id": cancelledEv.ID, "num_tickets": 2,
	})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 when booking cancelled event, got %d %s", w.Code, w.Body.String())
	}

	// Both attendees book 4 tickets -> both must appear in top-bookers
	_ = doJSON(t, router, http.MethodPost, "/api/v1/bookings", map[string]any{
		"attendee_id": a1.ID, "event_id": activeEv.ID, "num_tickets": 4,
	})
	_ = doJSON(t, router, http.MethodPost, "/api/v1/bookings", map[string]any{
		"attendee_id": a2.ID, "event_id": activeEv.ID, "num_tickets": 4,
	})

	w = doJSON(t, router, http.MethodGet, "/api/v1/attendees/top-bookers", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("top-bookers failed: %d", w.Code)
	}
	var topResp struct {
		Data []model.TopBookerResponse `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &topResp)
	if len(topResp.Data) != 2 {
		t.Fatalf("expected 2 tied top bookers, got %+v", topResp.Data)
	}
}
