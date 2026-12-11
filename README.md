# Event Management and Ticket Booking System

A production-structured REST API built with **Go**, **Gin**, **PostgreSQL (`pgx/v5`)**, and **Ent ORM**, implementing a strict 4-layer architecture (`Handler -> Service -> Repository -> Model`) for managing venues, events, attendees, and transactional ticket bookings.

---

## Tech Stack

- **Language**: Go (1.27+)
- **Web Framework**: Gin (`github.com/gin-gonic/gin`)
- **Database**: PostgreSQL 18 (`github.com/jackc/pgx/v5/stdlib`)
- **ORM & Migrations**: Ent (`entgo.io/ent`) + explicit SQL DDL (`migrations/001_init.sql`)
- **Logging**: Go standard library structured JSON logging (`log/slog`)
- **Testing**: Go `testing` + `net/http/httptest` + in-memory SQLite (`modernc.org/sqlite`) for end-to-end integration tests

---

## Architecture & Engineering Highlights

- **Strict Layered Separation**:
  - **Handler (`internal/handler`)**: HTTP transport only—parses path/query/JSON inputs, formats binding errors, maps domain errors to HTTP status codes, and delegates to services. Contains zero business logic.
  - **Service (`internal/service`)**: Domain validation, capacity checks, date/time ordering (`start_time < end_time`), email normalization, deletion guards, pagination normalization, and DTO mapping.
  - **Repository (`internal/repository`)**: Interface-driven Ent persistence, eager loading (`WithVenue`, `WithAttendee`, `WithEvent`), SQL-level aggregations (`GroupBy` + `ent.Sum`), and ACID transactions.
  - **Model (`internal/model`)**: Request/response DTOs, pagination types, and structured domain errors (`AppError`).
- **Transactional Ticket Booking & Concurrency Safety**:
  - `CreateBookingTx` runs inside a PostgreSQL transaction, verifies attendee/event existence and bookable status (`upcoming` / `ongoing`), and executes an atomic conditional update (`available_tickets >= num_tickets`) to prevent overbooking.
  - `CancelBookingTx` atomically transitions booking status from `confirmed` to `cancelled` and restores `available_tickets`.
  - Rollbacks are explicitly checked (`rollbackTx`), and responses are read inside the transaction snapshot before commit.
- **Validation, Security & Observability**:
  - Rejects empty request bodies, malformed JSON, wrong field types, non-positive IDs, empty `{}` update payloads, duplicate emails (`409 Conflict`), and overbooking (`409 Conflict`).
  - Fail-fast environment configuration (`DATABASE_URL` required; no hardcoded credentials).
  - Structured JSON logging via `log/slog` for startup, database, transaction rollback, and unexpected `500` errors without leaking internal details to clients.

---

## ER Diagram

```mermaid
erDiagram
    VENUES ||--o{ EVENTS : hosts
    EVENTS ||--o{ BOOKINGS : receives
    ATTENDEES ||--o{ BOOKINGS : makes

    VENUES {
        bigint id PK
        varchar name
        varchar address
        int max_capacity
        timestamptz created_at
        timestamptz updated_at
    }

    EVENTS {
        bigint id PK
        varchar name
        text description
        timestamptz event_date
        varchar start_time
        varchar end_time
        bigint venue_id FK
        int total_capacity
        int available_tickets
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }

    ATTENDEES {
        bigint id PK
        varchar name
        varchar email UK
        varchar phone
        timestamptz registered_at
        timestamptz updated_at
    }

    BOOKINGS {
        bigint id PK
        bigint attendee_id FK
        bigint event_id FK
        int num_tickets
        timestamptz booking_date
        varchar status
        timestamptz updated_at
    }
```

---

## Project Structure

- [cmd/api/main.go](cmd/api/main.go) — Application bootstrap, `slog` logger setup, dependency wiring, and HTTP server startup.
- [ent/schema/](ent/schema/) — Ent ORM schemas (`Venue`, `Event`, `Attendee`, `Booking`) and generated client code.
- [internal/config/](internal/config/) — Environment configuration loader and unit tests.
- [internal/database/](internal/database/) — PostgreSQL connection pool (`pgx/v5`) and Ent schema migration.
- [internal/model/](internal/model/) — Request/response DTOs, pagination types, and domain sentinel errors.
- [internal/repository/](internal/repository/) — Repository interfaces and Ent-backed implementations.
- [internal/service/](internal/service/) — Business logic, validation helpers, DTO mapping, and unit tests.
- [internal/handler/](internal/handler/) — Gin handlers, error/JSON binding helpers, router, and API integration tests.
- [migrations/001_init.sql](migrations/001_init.sql) — Explicit PostgreSQL DDL (PK, FK, `NOT NULL`, `UNIQUE`, `CHECK`, `DEFAULT`, and `INDEX` constraints).
- [docs/er-diagram.md](docs/er-diagram.md) — Standalone Mermaid ER diagram.
- [docs/postman_collection.json](docs/postman_collection.json) — Postman v2.1 collection covering all endpoints.
- [output/](output/) — Verified Postman and terminal output screenshots (`01`–`31`).
- Engineering & Quality Guides:
  - [DEVELOPMENT_GUIDELINES.md](DEVELOPMENT_GUIDELINES.md)
  - [CODE_REVIEW_CHECKLIST.md](CODE_REVIEW_CHECKLIST.md)
  - [TESTING_GUIDELINES.md](TESTING_GUIDELINES.md)
  - [AI_CODE_VALIDATION.md](AI_CODE_VALIDATION.md)

---

## Prerequisites

- Go 1.22+
- PostgreSQL 14+ (verified on PostgreSQL 18)

---

## Database Setup & Running the API

1. **Create the PostgreSQL database**:
   ```sql
   CREATE DATABASE event_booking;
   ```
2. **Apply the explicit DDL script** (adds `CHECK` constraints alongside Ent's auto-migration):
   ```powershell
   psql -U postgres -d event_booking -f migrations/001_init.sql
   ```
3. **Configure environment variables** (see [.env.example](.env.example)) and start the server:
   ```powershell
   $env:SERVER_PORT="8080"
   $env:DATABASE_URL="postgres://<user>:<password>@localhost:5432/event_booking?sslmode=disable"

   go run ./cmd/api
   ```
   *(If port `8080` is already in use locally, set `SERVER_PORT` to another port such as `18080`.)*

---

## Testing & Verification

Run formatting, static analysis, build, and the full uncached test suite:

```powershell
gofmt -s -w .
go vet ./...
go build ./...
go test -count=1 -v ./...
```

### Automated Test Coverage
- **Config Unit Tests (`internal/config`)**: Required `DATABASE_URL` validation and default `SERVER_PORT` behavior.
- **Service Unit Tests (`internal/service`)**: Venue deletion guard, event date/time/capacity/reference rules, capacity reduction below booked tickets, email validation/normalization, duplicate email conflict, non-positive ID guards, and empty `{}` update rejection.
- **API & Database Integration Tests (`internal/handler`)**: Full CRUD workflows, transactional booking & cancellation, overbooking & double-cancel prevention, cancelled event booking rejection, top-booker tie-breaking, all 7 required queries, and malformed/invalid JSON error handling.

---

## REST API Reference

### Health
- `GET /health` — Service health check (`200 OK`)

### Venues
- `POST /api/v1/venues` — Create venue (`201 Created`)
- `GET /api/v1/venues?page=1&limit=10` — List venues (`200 OK`)
- `GET /api/v1/venues/:id` — Get venue by ID (`200 OK`)
- `PUT /api/v1/venues/:id` — Update venue (`200 OK`)
- `DELETE /api/v1/venues/:id` — Delete venue (`204 No Content`, blocked with `409` if events reference it)

### Events
- `POST /api/v1/events` — Create event (`total_capacity <= venue.max_capacity`, `201 Created`)
- `GET /api/v1/events?search=&date=YYYY-MM-DD&status=&page=1&limit=10` — Search & filter events (`200 OK`)
- `GET /api/v1/events/upcoming` — List upcoming events (`200 OK`)
- `GET /api/v1/events/available` — List events with available tickets (`200 OK`)
- `GET /api/v1/events/full-capacity` — List events at full capacity (`200 OK`)
- `GET /api/v1/events/stats/tickets-booked` — Total confirmed tickets booked per event (`200 OK`)
- `GET /api/v1/events/:id` — Get event details with eager-loaded venue (`200 OK`)
- `PUT /api/v1/events/:id` — Update event (`200 OK`)
- `DELETE /api/v1/events/:id` — Delete event (`204 No Content`, blocked with `409` if confirmed bookings exist)
- `GET /api/v1/events/:id/bookings` — List bookings for an event (`200 OK`)

### Attendees
- `POST /api/v1/attendees` — Register attendee (unique email enforced, `201 Created`)
- `GET /api/v1/attendees?page=1&limit=10` — List attendees (`200 OK`)
- `GET /api/v1/attendees/top-bookers` — Attendees with maximum confirmed tickets booked (`200 OK`)
- `GET /api/v1/attendees/:id` — Get attendee by ID (`200 OK`)
- `PUT /api/v1/attendees/:id` — Update attendee (`200 OK`)
- `GET /api/v1/attendees/:id/bookings` — List bookings made by an attendee (`200 OK`)

### Bookings
- `POST /api/v1/bookings` — Book tickets transactionally (`201 Created`)
- `GET /api/v1/bookings/:id` — Get booking details with attendee & event (`200 OK`)
- `PATCH /api/v1/bookings/:id/cancel` — Cancel booking & restore available tickets (`200 OK`)

### Standard Error Responses
- `400 Bad Request` — Empty body, malformed JSON, wrong field types, invalid IDs/dates/times, capacity exceeded, or invalid foreign references
- `404 Not Found` — Resource does not exist
- `409 Conflict` — Duplicate email, overbooking, already cancelled booking, cancelled/completed event booking, or delete blocked by references
- `500 Internal Server Error` — Unexpected server/database error (logged internally via `slog`, generic message returned)

---

## Output Screenshots

All verified Postman API outputs and terminal test/database outputs are stored in [output/](output/):

### Successful API Requests (`01`–`21`)
| # | Endpoint / Action | Status | Screenshot |
|---|---|---|---|
| 01 | `GET /health` | `200 OK` | [01_health_check_200.png](output/01_health_check_200.png) |
| 02 | `POST /api/v1/venues` | `201 Created` | [02_create_venue_201.png](output/02_create_venue_201.png) |
| 03 | `GET /api/v1/venues` | `200 OK` | [03_list_venues_200.png](output/03_list_venues_200.png) |
| 04 | `GET /api/v1/venues/1` | `200 OK` | [04_get_venue_by_id_200.png](output/04_get_venue_by_id_200.png) |
| 05 | `PUT /api/v1/venues/1` | `200 OK` | [05_update_venue_200.png](output/05_update_venue_200.png) |
| 06 | `DELETE /api/v1/venues/1` | `204 No Content` | [06_delete_venue_204.png](output/06_delete_venue_204.png) |
| 07 | `POST /api/v1/events` | `201 Created` | [07_create_event_201.png](output/07_create_event_201.png) |
| 08 | `GET /api/v1/events?search=Go&status=upcoming` | `200 OK` | [08_search_filter_events_200.png](output/08_search_filter_events_200.png) |
| 09 | `GET /api/v1/events/upcoming` | `200 OK` | [09_list_upcoming_events_200.png](output/09_list_upcoming_events_200.png) |
| 10 | `GET /api/v1/events/available` | `200 OK` | [10_list_available_events_200.png](output/10_list_available_events_200.png) |
| 11 | `GET /api/v1/events/full-capacity` | `200 OK` | [11_list_full_capacity_events_200.png](output/11_list_full_capacity_events_200.png) |
| 12 | `GET /api/v1/events/stats/tickets-booked` | `200 OK` | [12_event_ticket_stats_200.png](output/12_event_ticket_stats_200.png) |
| 13 | `GET /api/v1/events/1/bookings` | `200 OK` | [13_get_event_bookings_200.png](output/13_get_event_bookings_200.png) |
| 14 | `POST /api/v1/attendees` | `201 Created` | [14_register_attendee_201.png](output/14_register_attendee_201.png) |
| 15 | `GET /api/v1/attendees/1` | `200 OK` | [15_get_attendee_by_id_200.png](output/15_get_attendee_by_id_200.png) |
| 16 | `PUT /api/v1/attendees/1` | `200 OK` | [16_update_attendee_200.png](output/16_update_attendee_200.png) |
| 17 | `POST /api/v1/bookings` | `201 Created` | [17_book_tickets_201.png](output/17_book_tickets_201.png) |
| 18 | `GET /api/v1/bookings/1` | `200 OK` | [18_get_booking_200.png](output/18_get_booking_200.png) |
| 19 | `GET /api/v1/attendees/1/bookings` | `200 OK` | [19_get_attendee_bookings_200.png](output/19_get_attendee_bookings_200.png) |
| 20 | `GET /api/v1/attendees/top-bookers` | `200 OK` | [20_get_top_bookers_200.png](output/20_get_top_bookers_200.png) |
| 21 | `PATCH /api/v1/bookings/1/cancel` | `200 OK` | [21_cancel_booking_200.png](output/21_cancel_booking_200.png) |

### Failed / Validation & Conflict Requests (`22`–`28`)
| # | Scenario | Status | Screenshot |
|---|---|---|---|
| 22 | Create Event with non-existent Venue | `400 Bad Request` | [22_error_create_event_venue_not_found_400.png](output/22_error_create_event_venue_not_found_400.png) |
| 23 | Get Bookings for non-existent Event | `404 Not Found` | [23_error_get_event_bookings_not_found_404.png](output/23_error_get_event_bookings_not_found_404.png) |
| 24 | Book Tickets for non-existent Event | `400 Bad Request` | [24_error_book_tickets_event_not_found_400.png](output/24_error_book_tickets_event_not_found_400.png) |
| 25 | Get non-existent Booking | `404 Not Found` | [25_error_get_booking_not_found_404.png](output/25_error_get_booking_not_found_404.png) |
| 26 | Cancel non-existent Booking | `404 Not Found` | [26_error_cancel_booking_not_found_404.png](output/26_error_cancel_booking_not_found_404.png) |
| 27 | Overbooking (`201` requested, `198` available) | `409 Conflict` | [27_error_overbooking_409.png](output/27_error_overbooking_409.png) |
| 28 | Duplicate Attendee Email Registration | `409 Conflict` | [28_error_duplicate_email_409.png](output/28_error_duplicate_email_409.png) |

### Terminal Test & Database Outputs (`29`–`31`)
| # | Verification | Screenshot |
|---|---|---|
| 29 | `go test -v -count=1 ./...` (Part 1: Config & Integration Workflow) | [29_terminal_go_test_part1.png](output/29_terminal_go_test_part1.png) |
| 30 | `go test -v -count=1 ./...` (Part 2: Handler & Service Tests) | [30_terminal_go_test_part2.png](output/30_terminal_go_test_part2.png) |
| 31 | PostgreSQL 18 `psql` `\dt` (`attendees`, `bookings`, `events`, `venues`) | [31_terminal_postgres_tables.png](output/31_terminal_postgres_tables.png) |
