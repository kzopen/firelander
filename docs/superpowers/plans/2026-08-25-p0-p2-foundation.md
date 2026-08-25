# FireLand P0-P2 Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Establish a buildable Go/Pitaya service through P2 with card-rule validation, dependency diagnostics, and Redis-backed account sessions.

**Architecture:** A standalone Pitaya v2 process loads YAML configuration, initializes MySQL/Redis clients with graceful degradation, and exposes auth handlers backed by a repository interface. The P1 card adapter stays pure and testable; P2 persistence is isolated behind `UserStore` so unit tests do not require external services.

**Tech Stack:** Go 1.26, Pitaya v2.11.24, MySQL driver, go-redis/v9, logrus, YAML v3, Vue 3/Vite scaffold deferred until P5.

## Global Constraints

- Preserve protocol routes and error codes in `docs/protocol.md`.
- Never log passwords or connection secrets.
- MySQL/Redis failures degrade to explicit error codes; startup must not panic.
- Run `gofmt`, `go build ./...`, `go vet ./...`, and `go test ./...` after implementation.

### Task 1: P0 service skeleton

Create `go.mod`, `config/config.yaml`, configuration loader, dependency clients, common errors, and `cmd/server/main.go`. Add a health endpoint and startup diagnostics.

### Task 2: P1 card algorithm adapter

Add a pure card validator/deck helper under `internal/algorithm` with table-driven tests covering normal cards, duplicates, invalid values, bombs, and rocket detection. Keep the adapter independent from DB/network code.

### Task 3: P2 auth and sessions

Add `internal/auth` models/service, in-memory test store, MySQL store, Redis session store, bcrypt password hashing, and Pitaya auth component handlers for register/login/guest/logout. Add tests for registration, login, invalid credentials, token lookup, and logout.

### Task 4: Verification

Run unit tests, static checks, build, and startup smoke test. Record MySQL authentication failure and Redis availability in delivery notes without embedding secrets.
