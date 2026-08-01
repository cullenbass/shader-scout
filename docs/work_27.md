# Work 27: main.go — OAuth Flow Integration

**Goal**: Integrate the OAuth flow into main — auto-auth when tokens are missing.

**File**: `main.go`

**Tasks**:
1. After config load, check if OAuth tokens are present:
   - If `cfg.Bungie.OAuthAccessToken` is empty:
     - Create Bungie client
     - Call `bungie.Authorize(client)`
     - Save tokens via `config.SaveOAuthTokens()`
     - Save updated config
     - If `--auth-only` flag: print success, exit 0
2. If tokens exist, check expiry:
   - Call `bungie.EnsureValidToken()` to refresh if needed
   - Save refreshed tokens

**Done when**: Program auto-auths on first run and refreshes expired tokens on subsequent runs.
