# Work 12: OAuth — Callback Server

**Goal**: Spin up a temporary HTTP server on localhost to receive the OAuth callback.

**File**: `internal/bungie/oauth.go`

**Tasks**:
1. Implement `startCallbackServer(expectedState string) (string, error)`:
   - Creates `http.Server` listening on `127.0.0.1:0` (random port)
   - Returns the actual listening address (e.g., `127.0.0.1:54321`)
   - Handles GET on `/`:
     - Extracts `code` and `state` query params
     - Compares `state` with `expectedState` (constant-time if possible, or simple == is fine)
     - If state mismatch, returns 400
     - If match, stores the `code` and returns a "Success! You can close this tab." HTML page
     - Shuts down the server after successful callback
   - Returns the auth code via a channel or closure variable

2. The redirect URI for Bungie will be `http://127.0.0.1:<port>/`

**Done when**: Callback server starts, accepts a valid redirect, extracts the code, and shuts down.
