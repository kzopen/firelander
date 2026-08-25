# MySQL Schema Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild the FireLand MySQL schema to match the MySQL design specification and update Go persistence code to use Unix-second timestamps and logical deletion.

**Architecture:** Keep the existing four table names and repository interfaces. The SQL schema owns only storage shape and indexes; the Go stores explicitly write timestamps and `is_deleted`, convert `time.Time` at the persistence boundary, and preserve current transactions. The destructive schema script is run against the configured `fireland` database after code and static verification.

**Tech Stack:** Go, `database/sql`, `go-sql-driver/mysql`, MySQL 8/InnoDB, UTF-8MB4.

## Global Constraints

- Existing data may be deleted because the user explicitly selected a clear-and-rebuild migration.
- All tables use InnoDB and utf8mb4; no foreign keys, triggers, procedures, or views.
- All tables contain `id`, `created_at`, `updated_at`, and `is_deleted`; time values are `BIGINT UNSIGNED` Unix seconds.
- All SQL lists columns explicitly and filters out logically deleted users.
- Preserve existing Go interfaces and transaction boundaries; do not add dependencies.
- Run `gofmt`, `go test ./...`, `go vet ./...`, and `go build ./...` before completion.

### Task 1: Add persistence boundary tests

**Files:**
- Create: `internal/auth/store_test.go`
- Create: `internal/room/sql_test.go`

**Interfaces:**
- Tests consume `SQLUserStore` and `SQLSettlementSink` through `sqlmock`-style behavior only if already available; otherwise use query-string helper tests that do not require an external service.
- Tests produce regression coverage for Unix-second conversion and explicit logical-delete/timestamp SQL values.

- [ ] **Step 1: Write failing tests** for a helper that converts a `time.Time` to Unix seconds and for the exact persistence arguments expected by user creation and settlement writes.
- [ ] **Step 2: Run `go test ./internal/auth ./internal/room` and confirm the new tests fail because the helper/explicit arguments do not yet exist.
- [ ] **Step 3: Keep the tests focused on observable behavior and avoid adding a new dependency solely for SQL mocking.

### Task 2: Implement Go persistence changes

**Files:**
- Modify: `internal/auth/store.go`
- Modify: `internal/room/sql.go`

**Interfaces:**
- Consumes existing `User`, `Settlement`, and `Action` types.
- Produces the same `Create`, `ByAccount`, and `Save` method signatures.

- [ ] **Step 1:** Add one package-local Unix-second helper where needed, using `0` for a zero `time.Time`.
- [ ] **Step 2:** Update user creation to insert explicit `created_at`, `updated_at`, and `is_deleted` values and asset row metadata in the existing transaction.
- [ ] **Step 3:** Update account lookup to select explicit columns and include `is_deleted = 0`.
- [ ] **Step 4:** Update settlement and play-log inserts to pass Unix seconds and explicit `created_at`, `updated_at`, and `is_deleted` values.
- [ ] **Step 5:** Run the focused tests, then `gofmt` on changed Go files.

### Task 3: Replace the schema and DSN configuration

**Files:**
- Modify: `docs/schema.sql`
- Modify: `config/config.yaml`

**Interfaces:**
- Produces the storage contract consumed by `SQLUserStore` and `SQLSettlementSink`.

- [ ] **Step 1:** Replace the four table definitions with destructive, rerunnable DDL using `BIGINT UNSIGNED` Unix-second fields, explicit defaults/comments, logical-delete columns, no foreign keys, and no automatic timestamp updates.
- [ ] **Step 2:** Keep index count at or below five per table; use unique indexes for account and asset identity and query indexes for record/action access.
- [ ] **Step 3:** Remove `parseTime=true` and `loc=Local` from the MySQL DSN because all persisted timestamps are integers.
- [ ] **Step 4:** Scan the schema for `DATETIME`, `TIMESTAMP`, `DATE`, `FOREIGN KEY`, `ON UPDATE`, and missing comments.

### Task 4: Run application and database verification

**Files:**
- No new source files.

- [ ] **Step 1:** Run `go test ./...`, `go vet ./...`, and `go build ./...`; fix any failures caused by the schema contract.
- [ ] **Step 2:** Execute `docs/schema.sql` against the configured local `fireland` database, which intentionally drops and recreates the four tables.
- [ ] **Step 3:** Query `information_schema` to confirm InnoDB, utf8mb4, required columns/types, no foreign keys, and expected indexes.
- [ ] **Step 4:** Re-run `go test ./...` after database verification and report any unavailable MySQL/credential failure without claiming the database was updated.
