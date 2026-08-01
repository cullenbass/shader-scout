# Work 11: OAuth — State Generation + Browser Opening

**Goal**: Generate CSRF state and open the browser to Bungie's OAuth authorize URL.

**File**: `internal/bungie/oauth.go`

**Tasks**:
1. Implement `generateState() (string, error)`:
   - Generate 32 random bytes via `crypto/rand`
   - Return hex-encoded string
2. Implement `buildAuthorizeURL(clientID uint, state string) string`:
   - Returns `https://www.bungie.net/en/OAuth/Authorize?client_id=<ID>&response_type=code&state=<STATE>`
3. Implement `openBrowser(url string) error`:
   - Switch on `runtime.GOOS`:
     - `darwin` → `exec.Command("open", url)`
     - `windows` → `exec.Command("cmd", "/c", "start", url)`
     - default → `exec.Command("xdg-open", url)`
   - If command fails, return an error containing the URL (caller prints it)

**Done when**: State is generated and browser opens (or URL is returned for manual copy).
