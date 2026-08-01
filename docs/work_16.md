# Work 16: Bungie API — Search Player by Global Name

**Goal**: Look up a Destiny 2 player's membership ID from their global name.

**File**: `internal/bungie/profile.go`

**Tasks**:
1. Define `PlayerSearchResponse` struct:
   - `MembershipID uint64`
   - `MembershipType uint`
   - `BannerColorKey string`
   - `BannerPath string`
   - `IconPath string`
   - `DisplayName string`
   - `PreviousDisplayName bool`
   - `DateLastPlayed int64`
   - `TitleBannerPath string`
2. Define `SearchDestinyPlayerResponse` wrapping a slice of `PlayerSearchResponse`
3. Implement `parseGlobalName(globalName string) (string, int, error)`:
   - Splits "Player#1234" into ("Player", 1234)
   - Returns error if format is invalid
4. Implement `SearchPlayer(client *Client, globalName string) (*PlayerSearchResponse, error)`:
   - Calls `POST /Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/`
   - Body: `formData=membershipType:{membershipType}&membershipName:{name}%23{tag}`
   - Or use JSON body per Bungie's current API spec
   - Returns first matching player

**Done when**: Global name resolves to a membership ID and platform type.
