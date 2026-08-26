# Tab Session Isolation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Store each browser tab's FireLand login state independently so three tabs can use three accounts concurrently.

**Architecture:** Add a focused storage adapter around the browser's `sessionStorage`. The Pinia session store will use this adapter for initial state, successful authentication persistence, and logout cleanup, then call `auth.resume` after reload so the server binds the restored token to the new WebSocket connection.

**Tech Stack:** Vue 3, Pinia 3, TypeScript, Node test runner, Vite.

## Global Constraints

- Keep the existing `fireland.uid`, `fireland.token`, and `fireland.nickname` key names.
- Use `sessionStorage`, never shared `localStorage`, for tab auth state.
- Preserve reload persistence within a tab and clear state on logout.
- Keep the new `auth.resume` protocol limited to restoring an existing token; do not change unrelated UI behavior.

### Task 1: Add a tab-scoped session storage adapter

**Files:**
- Create: `web/src/stores/sessionStorage.ts`
- Create: `web/tests/sessionStorage.test.ts`

**Interfaces:**
- Produces `createSessionStorage(storage: Storage)` with `read()`, `write(state)`, and `clear()` methods.

- [x] **Step 1: Write the failing test**

  Add tests that create two independent `Storage`-compatible objects, write one adapter, and assert the other adapter reads an empty state. Also assert that the same adapter can read persisted values and clear them.

- [x] **Step 2: Run the test to verify it fails**

  Run `node --import tsx --test web/tests/sessionStorage.test.ts`.
  Expected: FAIL because `../src/stores/sessionStorage.ts` does not exist.

- [x] **Step 3: Write the minimal implementation**

  Implement the adapter with the existing three keys, converting `uid` to and from a number and treating missing values as `0` or an empty string.

- [x] **Step 4: Run the test to verify it passes**

  Run `node --import tsx --test web/tests/sessionStorage.test.ts`.
  Expected: PASS.

### Task 2: Use the adapter in the Pinia session store

**Files:**
- Modify: `web/src/stores/session.ts`

**Interfaces:**
- Consumes `createSessionStorage` from Task 1.

- [x] **Step 1: Update initial state to read from the tab adapter**

  Construct the adapter with `sessionStorage` and initialize `uid`, `token`, and `nickname` from one `read()` result.

- [x] **Step 2: Update authentication persistence**

  Replace the three `localStorage.setItem` calls with one adapter `write()` call after a successful auth response.

- [x] **Step 3: Update logout cleanup**

  Replace the three `localStorage.removeItem` calls with the adapter `clear()` call.

- [x] **Step 4: Run the focused and existing tests**

  Run `node --import tsx --test web/tests/sessionStorage.test.ts web/tests/pomelo.protocol.test.ts`.
  Expected: all tests pass.

### Task 3: Verify the production bundle

**Files:**
- No source changes.

- [x] **Step 1: Build the web client**

  Run `npm run build --prefix web`.
  Expected: exit code `0` with a generated Vite bundle.

- [x] **Step 2: Check storage usage**

  Run `rg -n "localStorage|sessionStorage" web/src`.
  Expected: auth state is read, written, and cleared through the adapter using `sessionStorage`; no direct auth `localStorage` calls remain.

### Task 4: Restore the server-side connection session after reload

**Files:**
- Modify: `internal/auth/service.go`
- Modify: `internal/auth/store.go`
- Modify: `internal/auth/service_test.go`
- Modify: `internal/app/auth/component.go`
- Modify: `web/src/stores/session.ts`
- Modify: `web/src/App.vue`
- Modify: `docs/protocol.md`

**Interfaces:**
- Produces `auth.resume` with `{token}` input and the normal auth result output.

- [x] **Step 1: Validate a stored token and look up its user**

  `Service.Resume` calls `ResolveSession`, loads the user by UID, and returns the existing token plus server-owned nickname/avatar.

- [x] **Step 2: Bind the resumed user to the current WebSocket session**

  The auth component validates `ResumeRequest`, calls the service, binds the session, and returns the auth envelope.

- [x] **Step 3: Resume from the browser after reload**

  The Pinia store calls `auth.resume` when tab state exists, and `App.vue` waits for that call during mount before room actions proceed.

- [x] **Step 4: Run the complete verification suite**

  Run `node --experimental-strip-types --test web/tests/*.test.ts`, `npm run build --prefix web`, and `go test ./...` with repository-local Go cache directories.
