package bungie

import (
	"fmt"
	"net/http"
)

// DestinyDisplayProperties contains the human-readable fields of an item definition.
type DestinyDisplayProperties struct {
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
}

// DestinyInventoryItemDefinition is a minimal subset of the full manifest
// definition, containing only the fields we need for shader identification.
// The full definition is in the manifest SQLite database.
type DestinyInventoryItemDefinition struct {
	ItemHash           uint32                   `json:"itemHash"`
	ItemCategoryHashes []uint32                 `json:"itemCategoryHashes"`
	DisplayProperties  DestinyDisplayProperties `json:"displayProperties"`
}

// ManifestCache provides cached lookups of DestinyInventoryItemDefinition
// via the GET /Destiny2/Manifest/{entityType}/{hashIdentifier}/ endpoint.
// Each unique item hash is fetched at most once per process lifetime.
type ManifestCache struct {
	client *Client
	cache  map[uint32]*DestinyInventoryItemDefinition
}

// NewManifestCache creates a manifest cache bound to the given Bungie client.
func NewManifestCache(client *Client) *ManifestCache {
	return &ManifestCache{
		client: client,
		cache:  make(map[uint32]*DestinyInventoryItemDefinition),
	}
}

// GetItemDefinition looks up a single DestinyInventoryItemDefinition by item hash.
// Uses the GET /Destiny2/Manifest/DestinyInventoryItemDefinition/{hash}/ endpoint
// (Destiny2.GetDestinyEntityDefinition in the spec). Results are cached.
// Returns nil if the lookup fails (e.g., item hash not found in manifest).
func (mc *ManifestCache) GetItemDefinition(itemHash uint32) *DestinyInventoryItemDefinition {
	if def, ok := mc.cache[itemHash]; ok {
		return def
	}

	endpointURL := fmt.Sprintf("%s/Destiny2/Manifest/DestinyInventoryItemDefinition/%d/",
		BaseURL, itemHash)

	def, err := execute[DestinyInventoryItemDefinition](mc.client, http.MethodGet, endpointURL)
	if err != nil {
		// Cache nil to avoid retrying failed lookups.
		mc.cache[itemHash] = nil
		return nil
	}

	mc.cache[itemHash] = def
	return def
}

// IsShader reports whether the item with the given hash is a shader, as
// determined by checking whether its DestinyInventoryItemDefinition has
// ShaderCategoryHash (255991429) in its itemCategoryHashes.
func (mc *ManifestCache) IsShader(itemHash uint32) bool {
	def := mc.GetItemDefinition(itemHash)
	if def == nil {
		return false
	}
	for _, catHash := range def.ItemCategoryHashes {
		if catHash == ShaderCategoryHash {
			return true
		}
	}
	return false
}

// GetItemName returns the display name of the item with the given hash,
// or an empty string if the definition cannot be found.
func (mc *ManifestCache) GetItemName(itemHash uint32) string {
	def := mc.GetItemDefinition(itemHash)
	if def == nil {
		return ""
	}
	return def.DisplayProperties.Name
}
