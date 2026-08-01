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

// Membership type constants.
const (
	MembershipTypeAll         = 0
	MembershipTypeBungieNet   = 1
	MembershipTypePSN         = 2
	MembershipTypeXbox        = 3
)

// Component type constants for Destiny 2 profile/vendor requests.
const (
	ComponentProfiles             = 100
	ComponentProfileInventories   = 101
	ComponentCharacterProfiles    = 102
	ComponentCharacterInventories = 105
	ComponentVendors              = 200
	ComponentVendorSales          = 201
)
