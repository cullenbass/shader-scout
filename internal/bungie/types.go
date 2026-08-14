package bungie

import (
	"encoding/json"
	"strconv"
)

// FlexibleInt64 is an int64 that can be unmarshaled from either a JSON
// number (e.g. 123) or a JSON string (e.g. "123"). The Bungie API spec
// declares int64 fields as integers, but the live API serializes them as
// strings (to avoid precision loss in JavaScript). This type transparently
// handles both representations.

type FlexibleInt64 int64

// UnmarshalJSON implements json.Unmarshaler for FlexibleInt64, accepting
// both JSON numbers and JSON strings (with or without surrounding quotes).
func (f *FlexibleInt64) UnmarshalJSON(data []byte) error {
	// Try as a plain JSON integer first.
	var n int64
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexibleInt64(n)
		return nil
	}

	// Fall back to parsing as a quoted JSON string (Bungie's representation).
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "null" || s == "" {
		*f = 0
		return nil
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexibleInt64(val)
	return nil
}

// BungieResponse is the generic response envelope returned by all Bungie API endpoints.
type BungieResponse[T any] struct {
	Response           T               `json:"Response"`
	ErrorCode          int             `json:"ErrorCode"`
	ThrottleSeconds    int             `json:"ThrottleSeconds"`
	ErrorStatus        string          `json:"ErrorStatus"`
	Message            string          `json:"Message"`
	MessageData        json.RawMessage `json:"MessageData"`
	DetailedErrorTrace *string         `json:"DetailedErrorTrace"`
}

// Base API URLs and OAuth constants.
const (
	BaseURL           = "https://www.bungie.net/Platform"
	OAuthAuthorizeURL = "https://www.bungie.net/en/OAuth/Authorize"
	OAuthTokenURL     = "https://www.bungie.net/Platform/App/OAuth/token/"
	OAuthScope        = "ReadDestinyInventoryAndVault"
)

// Well-known item and vendor hashes.
//
// ShaderCategoryHash is the DestinyItemCategoryDefinition hash that marks an
// item as a shader. Note: older manifests used 255991429 ("Shader"), but the
// current manifest has removed that category; shaders now carry category 41
// ("Cosmetic", traitId "item.shader"). Verified against the live manifest.
const (
	ShaderCategoryHash = 41
	AdaVendorHash      = 350061650
)

// Membership type constants, matching BungieMembershipType enum in the spec.
// See bungie-openapi-2.json -> BungieMembershipType -> x-enum-values.
const (
	MembershipTypeAll       = -1  // "All" — only valid for searching (e.g. SearchDestinyPlayerByBungieName)
	MembershipTypeBungieNet = 254 // "BungieNext" — Bungie.net membership
	MembershipTypePSN       = 2   // "TigerPsn"
	MembershipTypeXbox      = 1   // "TigerXbox"
	MembershipTypeSteam     = 3   // "TigerSteam"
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
	ComponentCollectibles         = 800 // Collectibles — account-wide collection status (shaders live here)
)
