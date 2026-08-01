# Work 07: OAuth Credential Struct + Helpers

**Goal**: Define the OAuth token response types and persistence helpers.

**File**: `internal/config/oauth.go`

**Tasks**:
1. Define `OAuthTokenResponse` struct matching Bungie's token endpoint response:
   - `AccessToken string`
   - `RefreshToken string`
   - `ExpiresIn int`
   - `RefreshExpiresIn int`
   - `MembershipID uint64`
   - `TokenType string`
   - `Error string`
   - `ErrorDescription string`
2. Define `SaveOAuthTokens(cfg *Config)` helper that:
   - Updates `cfg.Bungie.OAuthAccessToken`, `OAuthRefreshToken`, `OAuthTokenExpiresAt`, `MembershipID`
   - Calls `Save()` to persist

**Done when**: OAuth response types are defined and tokens can be persisted into config.
