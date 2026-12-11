# Development Guidelines

## Architecture & Layering
- **Handlers (`internal/handler`)**: HTTP transport only (parse params, bind JSON, map errors, return JSON). Never place business rules or direct Ent queries in handlers.
- **Services (`internal/service`)**: All domain validation, capacity checks, normalization, and DTO mapping. Depend on repository interfaces, not concrete Ent types.
- **Repositories (`internal/repository`)**: All Ent ORM queries, predicates, eager loading, and transactions.
- **Models (`internal/model`)**: Request/response DTOs and domain sentinel errors (`AppError`).

## Go Conventions
- Always pass `context.Context` as the first parameter to repository and service methods.
- Return and handle errors explicitly; never silently discard `tx.Rollback()` (use `rollbackTx`) or DB errors.
- Use `log/slog` for structured logging; never log `DATABASE_URL` or credentials.
- Run `gofmt -s -w .`, `go vet ./...`, and `go test -v ./...` before committing.

## Database & Transactions
- Use transactions (`client.Tx(ctx)`) for multi-step mutations (`CreateBookingTx`, `CancelBookingTx`).
- Do not wrap simple single-table reads in transactions.
- Keep `migrations/001_init.sql` in sync with `ent/schema/*.go` (especially `CHECK` constraints that Ent's `Schema.Create` does not emit).
