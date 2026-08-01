# Work 08: Bungie API Types — Response Envelope + Constants

**Goal**: Define the Bungie API response envelope and well-known constants.

**File**: `internal/bungie/types.go`

**Tasks**:
1. Define `BungieResponse[T any]` struct:
   ```go
   type BungieResponse[T any] struct {
       Response        T               `json:"Response"`
       ErrorCode       int             `json:"ErrorCode"`
       ThrottleSeconds int             `json:"ThrottleSeconds"`
       ErrorStatus     string          `json:"ErrorStatus"`
       Message         string          `json:"Message"`
       MessageData     json.RawMessage `json:"MessageData"`
       DetailedErrorTrace *string      `json:"DetailedErrorTrace"`
   }
   ```
2. Define constants in a `const` block:
   - `BaseURL = "https://www.bungie.net/Platform"`
   - `OAuthAuthorizeURL = "https://www.bungie.net/en/OAuth/Authorize"`
   - `OAuthTokenURL = "https://www.bungie.net/platform/app/oauth/token/"`
   - `OAuthScope = "ReadDestinyInventoryAndVault"`
   - `ShaderCategoryHash = 255991429`
   - `AdaVendorHash = 2796748885`
   - `MembershipTypeAll = 0`
   - `MembershipTypeBungieNet = 1`
   - `MembershipTypePSN = 2`
   - `MembershipTypeXbox = 3`
3. Define component type constants:
   - `ComponentProfiles = 100`
   - `ComponentProfileInventories = 101`
   - `ComponentCharacterProfiles = 102`
   - `ComponentCharacterInventories = 105`
   - `ComponentVendors = 200`
   - `ComponentVendorSales = 201`

**Done when**: Types and constants compile and match the PLAN spec.
