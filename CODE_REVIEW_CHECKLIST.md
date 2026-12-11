# Code Review Checklist

## Correctness & Architecture
- [ ] Business logic resides in `internal/service`, not in `internal/handler` or `internal/repository`.
- [ ] Layer boundaries use interfaces (`VenueRepository`, `EventRepository`, `AttendeeRepository`, `BookingRepository`).
- [ ] All IDs (`> 0`), dates, time ranges (`start_time < end_time`), and capacities (`<= venue.max_capacity`) are validated.

## Error Handling & Security
- [ ] No hardcoded credentials, tokens, or connection strings (`DATABASE_URL` comes from env).
- [ ] Internal errors are logged via `slog.Error` and return a generic `500 internal server error` to clients.
- [ ] Empty `{}` update requests and malformed JSON return `400 Bad Request`.

## Database & Concurrency
- [ ] Multi-step mutations run inside `client.Tx(ctx)` with `defer rollbackTx(tx)` and explicit `tx.Commit()`.
- [ ] Ticket decrements use atomic conditional predicates (`AvailableTicketsGTE(numTickets)`).
- [ ] Reporting queries aggregate in SQL (`GroupBy` + `ent.Sum`) rather than loading full tables into Go memory.

## Verification
- [ ] `gofmt -l .` produces no unformatted files.
- [ ] `go vet ./...` passes with zero warnings.
- [ ] `go test -v ./...` passes without skipped or relaxed assertions.
