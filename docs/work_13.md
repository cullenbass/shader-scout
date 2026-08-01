# Work 13: OAuth — Token Exchange (Authorization Code → Tokens)

**Goal**: Exchange the authorization code for access/refresh tokens.

**File**: `internal/bungie/oauth.go`

**Tasks**:
1. Implement `exchangeCode(code string) (*OAuthTokenResponse, error)`:
   - POST to `https://www.bungie.net/platform/app/oauth/token/`
   - Body: `grant_type=authorization_code&code=<CODE>`
   - Header: `Authorization: Basic <base64(client_id:client_secret)>`
   - Header: `Content-Type: application/x-www-form-urlencoded`
   - Decode JSON response into `OAuthTokenResponse`
   - If `Error` field is non-empty, return an error

**Done when**: Auth code is exchanged for tokens from Bungie's token endpoint.
