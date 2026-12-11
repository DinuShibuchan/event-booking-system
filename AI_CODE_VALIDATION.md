# AI-Generated Code Validation Process

Before accepting any AI-generated or AI-modified code into this repository, verify all of the following:

1. **Requirement Alignment**: Confirm the change solves the exact requirement without altering unrelated working code.
2. **No Unnecessary Dependencies**: Inspect `go.mod` to ensure no redundant packages were added.
3. **No Hallucinated APIs**: Verify every Ent, Gin, `pgx`, and stdlib call against `go build ./...` and `go vet ./...`.
4. **Transaction & Concurrency Safety**: Review `CreateBookingTx` and `CancelBookingTx` to confirm `defer rollbackTx(tx)`, atomic `Where` predicates, and `tx.Commit()` ordering.
5. **Security & Secrets**: Check for hardcoded passwords, DSNs, or leaked internal errors in HTTP responses.
6. **Duplication & Clarity**: Ensure shared helpers (e.g., `requirePositiveID`, `queryBookingWithRelations`, `bindJSON`) are reused rather than duplicated.
7. **Static Analysis & Tests**: Run `gofmt -l .`, `go vet ./...`, and `go test -v ./...` after the final edit and inspect the actual output.
