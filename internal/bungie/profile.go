package bungie

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// PlayerSearchResponse matches the User.UserInfoCard definition from the Bungie API spec.
type PlayerSearchResponse struct {
	SupplementalDisplayName     string        `json:"supplementalDisplayName"`
	IconPath                    string        `json:"iconPath"`
	CrossSaveOverride           int           `json:"crossSaveOverride"`
	ApplicableMembershipTypes   []int         `json:"applicableMembershipTypes"`
	IsPublic                    bool          `json:"isPublic"`
	MembershipType              int           `json:"membershipType"`
	MembershipID                FlexibleInt64 `json:"membershipId"`
	DisplayName                 string        `json:"displayName"`
	BungieGlobalDisplayName     string        `json:"bungieGlobalDisplayName"`
	BungieGlobalDisplayNameCode int           `json:"bungieGlobalDisplayNameCode"`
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
//
// Uses POST /Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/ with
// a JSON body matching Bungie's User.ExactSearchRequest schema:
// {"displayName": "<name>", "displayNameCode": <tag>}
//
// Per the spec, membershipType = -1 ("All") is the only valid value for player
// searching (0 = "None" is not the same as "All").
func SearchPlayer(c *Client, globalName string) (*PlayerSearchResponse, error) {
	name, tag, err := parseGlobalName(globalName)
	if err != nil {
		return nil, fmt.Errorf("parse global name: %w", err)
	}

	// Build JSON body matching User.ExactSearchRequest.
	bodyBytes, err := json.Marshal(map[string]any{
		"displayName":     name,
		"displayNameCode": tag,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal search body: %w", err)
	}

	// Per the spec, membershipType = -1 ("All") is only valid for searching.
	endpointURL := fmt.Sprintf("%s/Destiny2/SearchDestinyPlayerByBungieName/%d/",
		BaseURL, MembershipTypeAll)

	req, err := http.NewRequest(http.MethodPost, endpointURL, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("create search request: %w", err)
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute search request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	var bungieResp BungieResponse[[]PlayerSearchResponse]
	if err := json.Unmarshal(respBody, &bungieResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	// Per the spec, ErrorCode = 1 is CommonSuccess.
	if bungieResp.ErrorCode != 1 {
		return nil, fmt.Errorf("bungie api error %d: %s",
			bungieResp.ErrorCode, bungieResp.ErrorStatus)
	}

	if len(bungieResp.Response) == 0 {
		return nil, fmt.Errorf("no player found for %q", globalName)
	}

	return &bungieResp.Response[0], nil
}

// ProfileResponse is the top-level response from GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/.
// It corresponds to Destiny.Responses.DestinyProfileResponse in the Bungie OpenAPI spec.
type ProfileResponse struct {
	Profile              SingleComponentResponseOfDestinyProfileComponent       `json:"profile"`
	ProfileInventory     SingleComponentResponseOfDestinyInventoryComponent     `json:"profileInventory"`
	Characters           DictionaryComponentResponseOfDestinyCharacterComponent `json:"characters"`
	CharacterInventories DictionaryComponentResponseOfDestinyInventoryComponent `json:"characterInventories"`
	ProfileCollectibles    SingleComponentResponseOfDestinyCollectiblesComponent   `json:"profileCollectibles"`
	CharacterCollectibles DictionaryComponentResponseOfDestinyCollectiblesComponent `json:"characterCollectibles"`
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
	UserInfo          UserInfoCard    `json:"userInfo"`
	DateLastPlayed    string          `json:"dateLastPlayed"`
	VersionsOwned     int             `json:"versionsOwned"`
	CharacterIds      []FlexibleInt64 `json:"characterIds"`
	SeasonHashes      []uint32        `json:"seasonHashes"`
	CurrentSeasonHash uint32          `json:"currentSeasonHash"`
}

// UserInfoCard matches User.UserInfoCard from the Bungie API spec.
type UserInfoCard struct {
	SupplementalDisplayName     string        `json:"supplementalDisplayName"`
	IconPath                    string        `json:"iconPath"`
	CrossSaveOverride           int           `json:"crossSaveOverride"`
	ApplicableMembershipTypes   []int         `json:"applicableMembershipTypes"`
	IsPublic                    bool          `json:"isPublic"`
	MembershipType              int           `json:"membershipType"`
	MembershipID                FlexibleInt64 `json:"membershipId"`
	DisplayName                 string        `json:"displayName"`
	BungieGlobalDisplayName     string        `json:"bungieGlobalDisplayName"`
	BungieGlobalDisplayNameCode int           `json:"bungieGlobalDisplayNameCode"`
}

// DestinyCharacterComponent is the "Characters" component (component type 200).
// It contains base properties of a character.
type DestinyCharacterComponent struct {
	MembershipID             FlexibleInt64 `json:"membershipId"`
	MembershipType           int           `json:"membershipType"`
	CharacterID              FlexibleInt64 `json:"characterId"`
	DateLastPlayed           string        `json:"dateLastPlayed"`
	MinutesPlayedThisSession FlexibleInt64 `json:"minutesPlayedThisSession"`
	MinutesPlayedTotal       FlexibleInt64 `json:"minutesPlayedTotal"`
	Light                    int           `json:"light"`
	Stats                    map[int]int   `json:"stats"`
	ClassHash                uint32        `json:"classHash"`
	EmblemPath               string        `json:"emblemPath"`
	BaseCharacterLevel       int           `json:"baseCharacterLevel"`
}

// SingleComponentResponseOfDestinyCollectiblesComponent wraps the Collectibles
// component (component type 800). The account-wide collection state lives in
// profileCollectibles; each entry maps a collectibleHash to a state value.
type SingleComponentResponseOfDestinyCollectiblesComponent struct {
	Data     DestinyCollectiblesComponent `json:"data"`
	Privacy  int                          `json:"privacy"`
	Disabled bool                         `json:"disabled"`
}

// DestinyCollectiblesComponent is the "Collectibles" component (component type 800).
// It contains the account-wide collectible state, keyed by collectible hash.
type DestinyCollectiblesComponent struct {
	Collectibles map[uint32]DestinyCollectibleComponent `json:"collectibles"`
}

// DictionaryComponentResponseOfDestinyCollectiblesComponent wraps the
// characterCollectibles component: a dictionary of collectible states keyed by
// character ID. Bungie splits collectibles across the profile and character
// levels — some shaders appear only in characterCollectibles, so both must be
// merged to determine true ownership.
type DictionaryComponentResponseOfDestinyCollectiblesComponent struct {
	Data     map[int64]DestinyCollectiblesComponent `json:"data"`
	Privacy  int                                    `json:"privacy"`
	Disabled bool                                   `json:"disabled"`
}

// DestinyCollectibleComponent represents the state of a single collectible.
// Per the spec, state is a bitfield of Destiny.DestinyCollectibleState:
// NotYetCollected = 1, NewlyCollected = 2, etc. A collectible is owned when
// the NotYetCollected bit (0x1) is clear.
type DestinyCollectibleComponent struct {
	State int `json:"state"`
}

// DestinyInventoryComponent is the "ProfileInventories" / "CharacterInventories" component
// (component types 102 / 201). It contains an array of inventory items.
type DestinyInventoryComponent struct {
	Items []DestinyItemComponent `json:"items"`
}

// DestinyItemComponent represents a single item in a Destiny 2 inventory.
// Note: itemCategoryHashes is NOT available here — it exists only in
// DestinyInventoryItemDefinition (the manifest definition, not the instance).
// To identify whether an item is a shader, look it up via the manifest cache.
type DestinyItemComponent struct {
	ItemHash                   uint32        `json:"itemHash"`
	ItemInstanceId             FlexibleInt64 `json:"itemInstanceId"`
	Quantity                   int           `json:"quantity"`
	BindStatus                 int           `json:"bindStatus"`
	Location                   int           `json:"location"`
	BucketHash                 uint32        `json:"bucketHash"`
	TransferStatus             int           `json:"transferStatus"`
	Lockable                   bool          `json:"lockable"`
	State                      int           `json:"state"`
	OverrideStyleItemHash      uint32        `json:"overrideStyleItemHash"`
	ExpirationDate             string        `json:"expirationDate"`
	IsWrapper                  bool          `json:"isWrapper"`
	TooltipNotificationIndexes []int         `json:"tooltipNotificationIndexes"`
	MetricHash                 uint32        `json:"metricHash"`
	VersionNumber              int           `json:"versionNumber"`
}

// ProfileData contains extracted character IDs, inventory items, and the
// account-wide collectible state from a Bungie profile.
type ProfileData struct {
	CharacterIDs   []FlexibleInt64
	ProfileItems   []DestinyItemComponent
	CharacterItems map[int64][]DestinyItemComponent
	// CollectedCollectibles maps a collectibleHash to true when the account has
	// collected it. Used to detect owned shaders (shaders live in collections).
	CollectedCollectibles map[uint32]bool
}

// GetProfile fetches the user's Destiny 2 profile with inventory and collectibles
// components. It calls GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/
// with components=100,102,200,201,800 (Profiles, ProfileInventories, Characters,
// CharacterInventories, Collectibles). The Collectibles component is required to
// know which shaders the player owns: shaders are collected account-wide rather
// than kept in inventory.
func GetProfile(c *Client, membershipID int64, membershipType int) (*ProfileData, error) {
	endpointURL := fmt.Sprintf("%s/Destiny2/%d/Profile/%d/?components=%d,%d,%d,%d,%d",
		BaseURL, membershipType, membershipID,
		ComponentProfiles, ComponentProfileInventories,
		ComponentCharacters, ComponentCharacterInventories, ComponentCollectibles)

	profileResp, err := execute[*ProfileResponse](c, http.MethodGet, endpointURL)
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

	// Extract account-wide collectible state (shaders are collected, not carried).
	// A collectible is owned when its state does not have the NotYetCollected bit
	// (0x1) set. Bungie splits collectibles across the profile and character
	// levels: some shaders (e.g. recent Eververse bright-dust rotations) appear
	// only in characterCollectibles, so merge both. Any collected entry at either
	// level counts as owned.
	collected := make(map[uint32]bool)
	if !(*profileResp).ProfileCollectibles.Disabled {
		for collectibleHash, comp := range (*profileResp).ProfileCollectibles.Data.Collectibles {
			if comp.State&1 == 0 {
				collected[collectibleHash] = true
			}
		}
	}
	if !(*profileResp).CharacterCollectibles.Disabled {
		for _, charComp := range (*profileResp).CharacterCollectibles.Data {
			for collectibleHash, comp := range charComp.Collectibles {
				if comp.State&1 == 0 {
					collected[collectibleHash] = true
				}
			}
		}
	}

	return &ProfileData{
		CharacterIDs:          characterIDs,
		ProfileItems:          profileItems,
		CharacterItems:        characterItems,
		CollectedCollectibles: collected,
	}, nil
}

// ExtractOwnedShaders iterates over the profile data and returns a map of
// owned shader item hashes. It checks both profile-level (vault) and
// character-level inventories.
//
// Since itemCategoryHashes is not available on DestinyItemComponent (it exists
// only in DestinyInventoryItemDefinition in the manifest), this function uses
// the ManifestCache to look up each unique item hash and determine whether it
// is a shader (i.e., its itemCategoryHashes contains ShaderCategoryHash).
// Results are cached to avoid redundant manifest lookups.
func ExtractOwnedShaders(profileData *ProfileData, mc *ManifestCache) map[uint32]bool {
	// Collect all unique item hashes from the profile and character inventories.
	hashSet := make(map[uint32]bool)
	for _, item := range profileData.ProfileItems {
		hashSet[item.ItemHash] = true
	}
	for _, charItems := range profileData.CharacterItems {
		for _, item := range charItems {
			hashSet[item.ItemHash] = true
		}
	}

	// Pre-fetch all manifest definitions concurrently so that subsequent
	// IsShader calls hit the cache instead of making sequential HTTP requests.
	uniqueHashes := make([]uint32, 0, len(hashSet))
	for h := range hashSet {
		uniqueHashes = append(uniqueHashes, h)
	}
	mc.PreloadDefinitions(uniqueHashes)

	// Now check which items are shaders (all lookups are cached).
	owned := make(map[uint32]bool)
	for _, item := range profileData.ProfileItems {
		if mc.IsShader(item.ItemHash) {
			owned[item.ItemHash] = true
		}
	}
	for _, charItems := range profileData.CharacterItems {
		for _, item := range charItems {
			if mc.IsShader(item.ItemHash) {
				owned[item.ItemHash] = true
			}
		}
	}

	return owned
}
