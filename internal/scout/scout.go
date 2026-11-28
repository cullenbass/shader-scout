package scout

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/cullenbass/shader-scout/internal/bungie"
	"github.com/cullenbass/shader-scout/internal/config"
)

// ShaderAlert represents a shader that is available for purchase but not owned.
type ShaderAlert struct {
	ItemHash   uint32
	Name       string
	Costs      []bungie.CostItem
	VendorName string
}

// Scout holds the Bungie API client and manifest cache used during checks.
// OwnedShaders is populated during RunCheck and used to cross-reference
// vendor sales.
type Scout struct {
	Client       *bungie.Client
	Manifest     *bungie.ManifestCache
	OwnedShaders map[uint32]bool
}

// NewScout creates a new Scout with the given Bungie client and manifest cache.
func NewScout(client *bungie.Client, mc *bungie.ManifestCache) *Scout {
	return &Scout{
		Client:       client,
		Manifest:     mc,
		OwnedShaders: make(map[uint32]bool),
	}
}

// CheckVendor compares the vendor's shader sales against the player's owned
// shaders and returns a list of alerts for shaders the player does not own.
// Ownership is determined two ways: an item physically in inventory, or a
// shader collected account-wide (collectibles). The collected set comes from
// the profile's Collectibles component (800).
func CheckVendor(s *Scout, vendorHash uint, vendorName string, sales []bungie.ShaderSale, collected map[uint32]bool) []ShaderAlert {
	var alerts []ShaderAlert

	for _, sale := range sales {
		if !s.OwnedShaders[sale.ItemHash] && !s.Manifest.IsCollected(sale.ItemHash, collected) {
			alerts = append(alerts, ShaderAlert{
				ItemHash:   sale.ItemHash,
				Name:       sale.Name,
				Costs:      sale.Costs,
				VendorName: vendorName,
			})
		}
	}

	return alerts
}

// PartitionIgnored splits alerts into the shaders to notify about and the
// shaders that were detected but muted by the config ignore list. Matching is
// done on item hash (the stable identity); names are display-only.
func PartitionIgnored(alerts []ShaderAlert, ignored map[uint32]bool) (toNotify, skipped []ShaderAlert) {
	for _, alert := range alerts {
		if ignored[alert.ItemHash] {
			skipped = append(skipped, alert)
			continue
		}
		toNotify = append(toNotify, alert)
	}
	return toNotify, skipped
}

// LogSkipped reports muted shaders on stdout so they are still visible in the
// run log even though no notification is sent for them. The same shader offered
// by several vendors collapses into one line listing every vendor it was seen at.
func LogSkipped(skipped []ShaderAlert) {
	type sighting struct {
		name    string
		vendors []string
	}

	order := make([]uint32, 0, len(skipped))
	byHash := make(map[uint32]*sighting, len(skipped))
	for _, alert := range skipped {
		seen, ok := byHash[alert.ItemHash]
		if !ok {
			byHash[alert.ItemHash] = &sighting{name: alert.Name, vendors: []string{alert.VendorName}}
			order = append(order, alert.ItemHash)
			continue
		}
		if seen.name == "" {
			seen.name = alert.Name
		}
		if !slices.Contains(seen.vendors, alert.VendorName) {
			seen.vendors = append(seen.vendors, alert.VendorName)
		}
	}

	for _, hash := range order {
		seen := byHash[hash]
		log.Printf("INFO: Seen, but ignored (on ignore list): %s at %s", displayName(seen.name, hash), strings.Join(seen.vendors, ", "))
	}
}

// IgnoreEntries turns alerts into config ignore entries, deduplicated by item
// hash and keeping the first name seen for each shader.
func IgnoreEntries(alerts []ShaderAlert) []config.IgnoredShader {
	seen := make(map[uint32]bool, len(alerts))
	entries := make([]config.IgnoredShader, 0, len(alerts))
	for _, alert := range alerts {
		if alert.ItemHash == 0 || seen[alert.ItemHash] {
			continue
		}
		seen[alert.ItemHash] = true
		entries = append(entries, config.IgnoredShader{
			ItemHash: alert.ItemHash,
			Name:     displayName(alert.Name, alert.ItemHash),
		})
	}
	return entries
}

// displayName falls back to a hash-based label when the manifest has no name,
// mirroring how the Discord embed labels unnamed shaders.
func displayName(name string, itemHash uint32) string {
	if name == "" {
		return fmt.Sprintf("Shader #%d", itemHash)
	}
	return name
}

// RunCheck performs the full end-to-end scout cycle:
//  1. Search player by global name to get membership ID + type.
//  2. Get profile with inventory + collectibles components (100, 102, 200, 201, 800).
//  3. Extract owned shaders from the profile (inventory + account-wide collectibles).
//  4. Pick a character ID (first available).
//  5. For each configured vendor, fetch sales and compare against owned shaders.
//  6. Return every alert for a shader the player does not own. The config ignore
//     list is NOT applied here — callers decide what to notify vs just log, via
//     PartitionIgnored (normal run) or IgnoreEntries (--ignore run).
func RunCheck(s *Scout, cfg *config.Config) ([]ShaderAlert, error) {
	// Search player to get membership ID + type.
	player, err := bungie.SearchPlayer(s.Client, cfg.Destiny.GlobalName)
	if err != nil {
		return nil, fmt.Errorf("search player: %w", err)
	}

	// Get profile with inventory components.
	profileData, err := bungie.GetProfile(s.Client, int64(player.MembershipID), player.MembershipType)
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}

	// Extract owned shaders using the manifest cache to identify which items are shaders.
	s.OwnedShaders = bungie.ExtractOwnedShaders(profileData, s.Manifest)

	// Pick a character ID (first available).
	if len(profileData.CharacterIDs) == 0 {
		return nil, fmt.Errorf("no characters found for membership %d", player.MembershipID)
	}
	characterID := fmt.Sprintf("%d", profileData.CharacterIDs[0])

	// For each configured vendor, fetch sales and compare.
	// If a vendor is unavailable (e.g., not yet unlocked by this character),
	// we log the error and skip it rather than failing the entire check.
	var allAlerts []ShaderAlert
	for _, vendorHash := range cfg.Vendors.Hashes {
		vendorData, err := bungie.GetVendorSales(s.Client, int64(player.MembershipID), player.MembershipType, characterID, vendorHash)
		if err != nil {
			log.Printf("WARN: vendor %d unavailable, skipping: %v", vendorHash, err)
			continue
		}

		// Extract only shader sales (filtered via manifest).
		shaderSales := bungie.ExtractShaderSales(vendorData, s.Manifest)
		vendorName := bungie.GetVendorName(s.Client, vendorHash)
		alerts := CheckVendor(s, vendorHash, vendorName, shaderSales, profileData.CollectedCollectibles)
		allAlerts = append(allAlerts, alerts...)
	}

	return allAlerts, nil
}
