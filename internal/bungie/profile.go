package bungie

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// PlayerSearchResponse matches the User.UserInfoCard definition from the Bungie API spec.
type PlayerSearchResponse struct {
	SupplementalDisplayName    string   `json:"supplementalDisplayName"`
	IconPath                   string   `json:"iconPath"`
	CrossSaveOverride          int      `json:"crossSaveOverride"`
	ApplicableMembershipTypes  []int    `json:"applicableMembershipTypes"`
	IsPublic                   bool     `json:"isPublic"`
	MembershipType             int      `json:"membershipType"`
	MembershipID               int64    `json:"membershipId"`
	DisplayName                string   `json:"displayName"`
	BungieGlobalDisplayName    string   `json:"bungieGlobalDisplayName"`
	BungieGlobalDisplayNameCode int     `json:"bungieGlobalDisplayNameCode"`
}

// parseGlobalName splits a Destiny 2 global name (e.g., "Player#1234") into
// the name and tag components. Returns an error if the format is invalid.
func parseGlobalName(globalName string) (string, int, error) {
	parts := strings.Split(globalName, "#")
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid global name format %q, expected Name#Tag", globalName)
	}
	name := parts[0]
	tag, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", 0, fmt.Errorf("invalid tag in global name %q: %w", globalName, err)
	}
	return name, tag, nil
}

// SearchPlayer looks up a Destiny 2 player by their global name (e.g., "Player#1234")
// and returns the first matching player result.
func SearchPlayer(c *Client, globalName string) (*PlayerSearchResponse, error) {
	name, tag, err := parseGlobalName(globalName)
	if err != nil {
		return nil, fmt.Errorf("parse global name: %w", err)
	}

	formData := fmt.Sprintf("membershipType:%d&membershipName:%s#%d",
		MembershipTypeAll, name, tag)
	encoded := url.Values{"formData": {formData}}.Encode()

	req, err := http.NewRequest(http.MethodPost, BaseURL+"/Destiny2/SearchDestinyPlayerByBungieName/"+strconv.Itoa(MembershipTypeAll), strings.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("create search request: %w", err)
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute search request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	var bungieResp BungieResponse[[]PlayerSearchResponse]
	if err := json.Unmarshal(body, &bungieResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if bungieResp.ErrorCode != 0 {
		return nil, fmt.Errorf("bungie api error %d: %s", bungieResp.ErrorCode, bungieResp.ErrorStatus)
	}

	if len(bungieResp.Response) == 0 {
		return nil, fmt.Errorf("no player found for %q", globalName)
	}

	return &bungieResp.Response[0], nil
}

// ProfileResponse is the top-level response from GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/.
// It corresponds to Destiny.Responses.DestinyProfileResponse in the Bungie OpenAPI spec.
type ProfileResponse struct {
	Profile           SingleComponentResponseOfDestinyProfileComponent `json:"profile"`
	ProfileInventory  SingleComponentResponseOfDestinyInventoryComponent `json:"profileInventory"`
	Characters        DictionaryComponentResponseOfDestinyCharacterComponent `json:"characters"`
	CharacterInventories DictionaryComponentResponseOfDestinyInventoryComponent `json:"characterInventories"`
}

// SingleComponentResponse wraps a single component with privacy and disabled status.
type SingleComponentResponseOfDestinyProfileComponent struct {
	Data     DestinyProfileComponent `json:"data"`
	Privacy  int                     `json:"privacy"`
	Disabled bool                    `json:"disabled"`
}

type SingleComponentResponseOfDestinyInventoryComponent struct {
	Data     DestinyInventoryComponent `json:"data"`
	Privacy  int                       `json:"privacy"`
	Disabled bool                      `json:"disabled"`
}

// DictionaryComponentResponse wraps a map of component data keyed by entity ID.
type DictionaryComponentResponseOfDestinyCharacterComponent struct {
	Data     map[int64]DestinyCharacterComponent `json:"data"`
	Privacy  int                                 `json:"privacy"`
	Disabled bool                                `json:"disabled"`
}

type DictionaryComponentResponseOfDestinyInventoryComponent struct {
	Data     map[int64]DestinyInventoryComponent `json:"data"`
	Privacy  int                                 `json:"privacy"`
	Disabled bool                                `json:"disabled"`
}

// DestinyProfileComponent is the "Profiles" component (component type 100).
// It contains basic profile information and character IDs.
type DestinyProfileComponent struct {
	UserInfo         UserInfoCard `json:"userInfo"`
	DateLastPlayed   string       `json:"dateLastPlayed"`
	VersionsOwned    int          `json:"versionsOwned"`
	CharacterIds     []int64      `json:"characterIds"`
	SeasonHashes     []uint32     `json:"seasonHashes"`
	CurrentSeasonHash uint32      `json:"currentSeasonHash"`
}

// UserInfoCard matches User.UserInfoCard from the Bungie API spec.
type UserInfoCard struct {
	SupplementalDisplayName     string `json:"supplementalDisplayName"`
	IconPath                    string `json:"iconPath"`
	CrossSaveOverride           int    `json:"crossSaveOverride"`
	ApplicableMembershipTypes   []int  `json:"applicableMembershipTypes"`
	IsPublic                    bool   `json:"isPublic"`
	MembershipType              int    `json:"membershipType"`
	MembershipID                int64  `json:"membershipId"`
	DisplayName                 string `json:"displayName"`
	BungieGlobalDisplayName     string `json:"bungieGlobalDisplayName"`
	BungieGlobalDisplayNameCode int    `json:"bungieGlobalDisplayNameCode"`
}

// DestinyCharacterComponent is the "Characters" component (component type 102).
// It contains base properties of a character.
type DestinyCharacterComponent struct {
	MembershipID           int64            `json:"membershipId"`
	MembershipType         int              `json:"membershipType"`
	CharacterID            int64            `json:"characterId"`
	DateLastPlayed         string           `json:"dateLastPlayed"`
	MinutesPlayedThisSession int64          `json:"minutesPlayedThisSession"`
	MinutesPlayedTotal     int64            `json:"minutesPlayedTotal"`
	Light                  int              `json:"light"`
	Stats                  map[int]int      `json:"stats"`
	ClassHash              uint32           `json:"classHash"`
	EmblemPath             string           `json:"emblemPath"`
	BaseCharacterLevel     int              `json:"baseCharacterLevel"`
}

// DestinyInventoryComponent is the "ProfileInventories" / "CharacterInventories" component
// (component types 101 / 105). It contains an array of inventory items.
type DestinyInventoryComponent struct {
	Items []DestinyItemComponent `json:"items"`
}

// DestinyItemComponent represents a single item in a Destiny 2 inventory.
// Note: itemCategoryHashes is NOT available here — it exists only in
// DestinyInventoryItemDefinition (the manifest definition, not the instance).
type DestinyItemComponent struct {
	ItemHash               uint32   `json:"itemHash"`
	ItemInstanceId         int64    `json:"itemInstanceId"`
	Quantity               int      `json:"quantity"`
	BindStatus             int      `json:"bindStatus"`
	Location               int      `json:"location"`
	BucketHash             uint32   `json:"bucketHash"`
	TransferStatus         int      `json:"transferStatus"`
	Lockable               bool     `json:"lockable"`
	State                  int      `json:"state"`
	OverrideStyleItemHash  uint32   `json:"overrideStyleItemHash"`
	ExpirationDate         string   `json:"expirationDate"`
	IsWrapper              bool     `json:"isWrapper"`
	TooltipNotificationIndexes []int `json:"tooltipNotificationIndexes"`
	MetricHash             uint32   `json:"metricHash"`
	VersionNumber          int      `json:"versionNumber"`
}

// ProfileData contains extracted character IDs and inventory items from a Bungie profile.
type ProfileData struct {
	CharacterIDs   []int64
	ProfileItems   []DestinyItemComponent
	CharacterItems map[int64][]DestinyItemComponent
}

// GetProfile fetches the user's Destiny 2 profile with inventory components.
// It calls GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/ with
// components=100,101,102,105 (Profiles, ProfileInventories, Characters, CharacterInventories).
func GetProfile(c *Client, membershipID int64, membershipType int) (*ProfileData, error) {
	url := fmt.Sprintf("%s/Destiny2/%d/Profile/%d/?components=%d,%d,%d,%d",
		BaseURL, membershipType, membershipID,
		ComponentProfiles, ComponentProfileInventories,
		ComponentCharacterProfiles, ComponentCharacterInventories)

	profileResp, err := execute[*ProfileResponse](c, http.MethodGet, url)
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}

	// Extract character IDs from the profile component.
	characterIDs := (*profileResp).Profile.Data.CharacterIds
	if len(characterIDs) == 0 {
		return nil, fmt.Errorf("no characters found for membership %d", membershipID)
	}

	// Extract profile-level (vault) inventory items.
	var profileItems []DestinyItemComponent
	if !(*profileResp).ProfileInventory.Disabled {
		profileItems = (*profileResp).ProfileInventory.Data.Items
	}

	// Extract character-level inventory items.
	characterItems := make(map[int64][]DestinyItemComponent)
	if !(*profileResp).CharacterInventories.Disabled {
		for charID, invComp := range (*profileResp).CharacterInventories.Data {
			characterItems[charID] = invComp.Items
		}
	}

	return &ProfileData{
		CharacterIDs:   characterIDs,
		ProfileItems:   profileItems,
		CharacterItems: characterItems,
	}, nil
}

// ExtractOwnedShaders iterates over the profile data and returns a map of
// owned shader item hashes. It checks both profile-level (vault) and
// character-level inventories.
//
// Note: itemCategoryHashes is not available on DestinyItemComponent (it exists
// only in DestinyInventoryItemDefinition, the manifest). This function requires
// a pre-populated set of known shader item hashes to filter against.
func ExtractOwnedShaders(profileData *ProfileData, shaderHashes map[uint32]bool) map[uint32]bool {
	owned := make(map[uint32]bool)

	// Check profile-level (vault) inventory.
	for _, item := range profileData.ProfileItems {
		if shaderHashes[item.ItemHash] {
			owned[item.ItemHash] = true
		}
	}

	// Check character-level inventories.
	for _, charItems := range profileData.CharacterItems {
		for _, item := range charItems {
			if shaderHashes[item.ItemHash] {
				owned[item.ItemHash] = true
			}
		}
	}

	return owned
}
