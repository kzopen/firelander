# FireLand MySQL Schema Redesign

## Goal

Rebuild the `fireland` MySQL schema from scratch according to `docs/mysql设计规范.md`, update the Go persistence code to match, and verify the rebuilt database.

The user selected a destructive rebuild. Existing rows in the four managed tables may be deleted. Existing table names remain unchanged (`user`, `user_asset`, `room_record`, `play_log`) to minimize unrelated SQL and application changes; plural table naming is treated as a recommendation rather than a required migration for this task.

## Schema

All tables use InnoDB, `utf8mb4`, and `utf8mb4_0900_ai_ci` when supported by the target MySQL version. Every table has a single-column `id` primary key plus `created_at` and `updated_at` Unix-second `BIGINT UNSIGNED` columns. Every business field is `NOT NULL` with an explicit default unless the field is inherently optional. Every field and table has a business comment.

- `user`: keep account authentication fields, add `is_deleted`, and use a unique index on `(account, is_deleted)` so a logically deleted account can be reused. Passwords remain bcrypt hashes only.
- `user_asset`: add its own `id`, timestamps, and `is_deleted`; retain a unique `(user_id, is_deleted)` index. The application transaction creates the asset row, with no foreign key.
- `room_record`: use `BIGINT UNSIGNED` for the high-growth record id, convert `start_time` and `end_time` to Unix seconds, add `updated_at` and `is_deleted`, and retain only query-driven indexes within the five-index limit.
- `play_log`: use a `BIGINT UNSIGNED` high-growth id, add `created_at`, `updated_at`, and `is_deleted`, and retain the `(record_id, round)` query index.

The rebuild script uses `DROP TABLE IF EXISTS` followed by complete `CREATE TABLE` statements. It has no foreign keys, triggers, procedures, views, or database-managed `ON UPDATE` timestamps.

## Application Changes

`internal/auth/store.go` will:

- insert explicit `created_at`, `updated_at`, and `is_deleted` values for `user` and `user_asset`;
- query only non-deleted users;
- keep the existing transaction boundary and duplicate-account handling.

`internal/room/sql.go` will:

- convert `Settlement.StartedAt` and `Settlement.EndedAt` to Unix seconds in Go;
- insert explicit timestamp and logical-delete values for `room_record` and `play_log`;
- continue writing the room record and all actions in one transaction.

`config/config.yaml` will remove the obsolete `parseTime=true` DSN option because database timestamps are no longer scanned as `time.Time`.

## Testing and Verification

Before implementation, add focused tests for timestamp conversion and SQL statement behavior using the existing repository test style and no external services. Run the red test first, then implement the minimal code. Finish with:

- `gofmt -w` on changed Go files;
- `go test ./...`;
- `go vet ./...`;
- `go build ./...`;
- MySQL schema execution against the configured `fireland` database;
- information-schema checks confirming table engines, timestamp types, logical-delete columns, absence of foreign keys, and expected indexes.

If MySQL is unavailable or credentials fail, report the exact verification failure and leave the schema file and code changes intact without claiming the database was updated.
