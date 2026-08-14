package bungie

import (
	"fmt"
	"net/http"
	"sync"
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
	CollectibleHash    uint32                   `json:"collectibleHash"`
	DisplayProperties  DestinyDisplayProperties `json:"displayProperties"`
}

// ManifestCache provides cached lookups of DestinyInventoryItemDefinition
// via the GET /Destiny2/Manifest/{entityType}/{hashIdentifier}/ endpoint.
// Each unique item hash is fetched at most once per process lifetime.
type ManifestCache struct {
	client *Client
	cache  map[uint32]*DestinyInventoryItemDefinition
	mu     sync.Mutex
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
	// Check cache first.
	mc.mu.Lock()
	if def, ok := mc.cache[itemHash]; ok {
		mc.mu.Unlock()
		return def
	}
	mc.mu.Unlock()

	endpointURL := fmt.Sprintf("%s/Destiny2/Manifest/DestinyInventoryItemDefinition/%d/",
		BaseURL, itemHash)

	def, err := execute[DestinyInventoryItemDefinition](mc.client, http.MethodGet, endpointURL)

	mc.mu.Lock()
	defer mc.mu.Unlock()
	if err != nil {
		// Cache nil to avoid retrying failed lookups.
		mc.cache[itemHash] = nil
		return nil
	}
	mc.cache[itemHash] = def
	return def
}

// PreloadDefinitions fetches manifest definitions for the given hashes
// concurrently (up to maxConcurrent in-flight requests) and caches them.
// This is used to batch-fetch all item definitions before checking for
// shaders, avoiding sequential HTTP round-trips.
func (mc *ManifestCache) PreloadDefinitions(hashes []uint32) {
	const maxConcurrent = 20

	// Deduplicate: skip hashes already in the cache.
	var toFetch []uint32
	for _, h := range hashes {
		mc.mu.Lock()
		_, cached := mc.cache[h]
		mc.mu.Unlock()
		if !cached {
			toFetch = append(toFetch, h)
		}
	}

	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for _, h := range toFetch {
		wg.Add(1)
		go func(hash uint32) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			mc.GetItemDefinition(hash)
		}(h)
	}
	wg.Wait()
}

// IsShader reports whether the item with the given hash is a shader, as
// determined by checking whether its DestinyInventoryItemDefinition has
// ShaderCategoryHash (41) in its itemCategoryHashes.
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

// IsCollected reports whether the player has unlocked the given item in their
// collections. Shaders are collectibles: an item's DestinyInventoryItemDefinition
// carries a collectibleHash, and the profile's Collectibles component (800) maps
// each collectibleHash to a state. A collectible is owned when the
// NotYetCollected bit (0x1) is clear. Items without a collectibleHash (e.g.
// legacy shaders not in collections) are reported as not collected; callers
// should fall back to the inventory-based owned set in that case.
func (mc *ManifestCache) IsCollected(itemHash uint32, collected map[uint32]bool) bool {
	def := mc.GetItemDefinition(itemHash)
	if def == nil || def.CollectibleHash == 0 {
		return false
	}
	return collected[def.CollectibleHash]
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
