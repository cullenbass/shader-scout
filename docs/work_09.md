# Work 09: Bungie HTTP Client — Base Setup

**Goal**: Create the HTTP client with API key header injection.

**File**: `internal/bungie/client.go`

**Tasks**:
1. Define `Client` struct:
   ```go
   type Client struct {
       httpClient  *http.Client
       apiKey      string
       accessToken string
       refreshToken string
       clientID    uint
       clientSecret string
   }
   ```
2. Implement `NewClient(apiKey string, httpClient *http.Client) *Client`
3. Implement `SetOAuthTokens(accessToken, refreshToken string)` method
4. Implement `doRequest(method, url string, body io.Reader) (*http.Response, error)`:
   - Creates `http.Request`
   - Adds `X-API-Key` header from `apiKey`
   - Adds `Authorization: Bearer <accessToken>` if token is set
   - Executes via `httpClient.Do`

**Done when**: Client can make requests with the API key header attached.
