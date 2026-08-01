# Work 15: OAuth — Full Authorization Flow

**Goal**: Wire together state generation, browser open, callback server, and token exchange into one `Authorize()` function.

**File**: `internal/bungie/oauth.go`

**Tasks**:
1. Implement `Authorize(client *Client) (*OAuthTokenResponse, error)`:
   - Generate state
   - Build authorize URL
   - Start callback server (gets redirect URI port)
   - Open browser
   - Wait for callback server to return auth code
   - Exchange code for tokens
   - Return token response

**Done when**: `Authorize()` runs the full OAuth flow and returns tokens.
