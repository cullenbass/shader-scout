# Work 10: Bungie HTTP Client — Response Envelope Handling

**Goal**: Add helper to execute a request and unwrap Bungie's response envelope.

**File**: `internal/bungie/client.go`

**Tasks**:
1. Implement `execute[T any](method, url string) (*T, error)`:
   - Calls `doRequest`
   - Reads response body
   - Decodes JSON into `BungieResponse[T]`
   - If `ErrorCode` indicates failure, return an error with the Bungie error message
   - If `ThrottleSeconds > 0`, sleep for that duration and retry once
   - Return the `Response` field

**Done when**: `execute()` unwraps the Bungie envelope, handles errors, and retries on throttling.
