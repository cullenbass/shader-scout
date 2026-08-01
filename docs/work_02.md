# Work 02: Config Struct Definition

**Goal**: Define the Go structs that map to the TOML config file.

**File**: `internal/config/config.go`

**Tasks**:
1. Create the `Config` struct with nested sections:
   - `Bungie BungieConfig` — tagged `toml:"bungie"`
   - `Discord DiscordConfig` — tagged `toml:"discord"`
   - `Destiny DestinyConfig` — tagged `toml:"destiny"`
   - `Vendors VendorsConfig` — tagged `toml:"vendors"`
2. Create `BungieConfig` with fields:
   - `APIKey string`
   - `ClientID uint`
   - `ClientSecret string`
   - `OAuthAccessToken string`
   - `OAuthRefreshToken string`
   - `OAuthTokenExpiresAt int64`
   - `MembershipID uint64`
3. Create `DiscordConfig` with fields:
   - `Token string`
   - `ChannelID string`
4. Create `DestinyConfig` with fields:
   - `GlobalName string`
5. Create `VendorsConfig` with fields:
   - `Hashes []uint`

**Done when**: Structs are defined and compile.
