# Testing Guidelines

## Test Layers
1. **Unit Tests (`internal/config/*_test.go`, `internal/service/*_test.go`)**:
   - Test config validation, business rules, date/time bounds, email normalization, and error kinds using lightweight mock repositories.
2. **Integration & API Tests (`internal/handler/api_integration_test.go`)**:
   - Wire the real Gin router, services, and Ent repositories against an in-memory SQLite database (`modernc.org/sqlite`) with `_pragma=foreign_keys(1)`.
   - Verify HTTP status codes, JSON response structures, pagination, filtering, transactional booking/cancellation, overbooking prevention, and all 7 reporting queries.

## Running Tests
```powershell
go test -v ./...
```

## Rules
- Never claim tests pass without executing them after the final edit.
- Test both happy paths and failure/rollback paths (e.g., `400`, `404`, `409`).
- When adding a new endpoint or business rule, add at least one unit test and one integration test case.
