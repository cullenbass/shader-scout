package bungie

import "encoding/json"

// BungieResponse is the generic response envelope returned by all Bungie API endpoints.
type BungieResponse[T any] struct {
	Response             T               `json:"Response"`
	ErrorCode            int             `json:"ErrorCode"`
	ThrottleSeconds      int             `json:"ThrottleSeconds"`
	ErrorStatus          string          `json:"ErrorStatus"`
	Message              string          `json:"Message"`
	MessageData          json.RawMessage `json:"MessageData"`
	DetailedErrorTrace   *string         `json:"DetailedErrorTrace"`
}

// Base API URLs and OAuth constants.
const (
	BaseURL           = "https://www.bungie.net/Platform"
	OAuthAuthorizeURL = "https://www.bungie.net/en/OAuth/Authorize"
	OAuthTokenURL     = "https://www.bungie.net/Platform/App/OAuth/token/"
	OAuthScope        = "ReadDestinyInventoryAndVault"
)

// Well-known item and vendor hashes.
const (
	ShaderCategoryHash = 255991429
	AdaVendorHash      = 2796748885
)

// Membership type constants, matching BungieMembershipType enum in the spec.
// See bungie-openapi-2.json -> BungieMembershipType -> x-enum-values.
const (
	MembershipTypeAll         = -1 // "All" — only valid for searching (e.g. SearchDestinyPlayerByBungieName)
	MembershipTypeBungieNet   = 254 // "BungieNext" — Bungie.net membership
	MembershipTypePSN         = 2   // "TigerPsn"
	MembershipTypeXbox        = 1   // "TigerXbox"
	MembershipTypeSteam       = 3   // "TigerSteam"
)

// Component type constants for Destiny 2 profile/vendor requests.
// Values match Destiny.DestinyComponentType enum in the spec.
// See bungie-openapi-2.json -> DestinyComponentType -> x-enum-values.
const (
	ComponentProfiles             = 100 // Profiles — basic profile info + character IDs
	ComponentProfileInventories   = 102 // ProfileInventories — profile-level inventory (vault)
	ComponentCharacters           = 200 // Characters — character summary info
	ComponentCharacterInventories = 201 // CharacterInventories — non-equipped character items
	ComponentVendors              = 400 // Vendors — vendor base info
	ComponentVendorSales          = 402 // VendorSales — items a vendor is selling
)
