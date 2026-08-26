# Tab Session Isolation Design

## Goal

Allow three tabs in the same browser to stay signed in as three different FireLand accounts without one tab overwriting another tab's login state.

## Design

The web client will store the current tab's `uid`, `token`, and `nickname` in `sessionStorage` under the existing `fireland.*` keys. `sessionStorage` is scoped to the top-level browsing context, so each normal browser tab gets an independent auth snapshot while reloads in that tab preserve it. The existing module-level Pomelo client remains tab-local because each tab loads its own JavaScript document and owns its own WebSocket.

The Pinia session store will read, write, and clear only the tab-scoped storage. On a reload, the client will call `auth.resume` with the stored token so the new WebSocket connection is bound to the same server session before room actions are allowed. Each tab still opens and restores its own WebSocket connection.

## Error Handling

Authentication behavior and error messages remain unchanged. If a tab's connection fails, only that tab's in-memory state is affected. Logout clears only that tab's storage and disconnects only that tab's client.

## Testing

Add a small storage adapter test that uses two independent storage objects and verifies values written by one adapter are invisible to the other, while reload-style reads from the same adapter preserve values. Run the existing protocol tests and the production web build as regression checks.
