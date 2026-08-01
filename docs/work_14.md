# Work 14: OAuth — Token Refresh

**Goal**: Refresh an expired access token using the refresh token.

**File**: `internal/bungie/oauth.go`

**Tasks**:
1. Implement `refreshToken(client *Client) (*OAuthTokenResponse, error)`:
   - POST to `https://www.bungie.net/platform/app/oauth/token/`
   - Body: `grant_type=refresh_token&refresh_token=<REFRESH_TOKEN>`
   - Header: `Authorization: Basic <base64(client_id:client_secret)>`
   - Decode JSON response into `OAuthTokenResponse`
2. Implement `isTokenExpired(expiresAt int64, bufferSeconds int) bool`:
   - Returns true if `time.Now().Unix() + bufferSeconds >= expiresAt`
3. Implement `EnsureValidToken(client *Client, expiresAt int64) error`:
   - If `isTokenExpired(expiresAt, 300)` (5-min buffer), call `refreshToken`
   - Update client's access token and expiry from response

**Done when**: Expired tokens are automatically refreshed before API calls.
