package scout

import (
	"fmt"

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

// Scout holds the Bungie API client and the set of owned shader hashes.
type Scout struct {
	Client       *bungie.Client
	OwnedShaders map[uint32]bool
}

// NewScout creates a new Scout with the given Bungie client and owned shader set.
func NewScout(client *bungie.Client, ownedShaders map[uint32]bool) *Scout {
	return &Scout{
		Client:       client,
		OwnedShaders: ownedShaders,
	}
}

// CheckVendor compares the vendor's shader sales against the owned shader set
// and returns a list of alerts for shaders the player does not own.
func CheckVendor(s *Scout, vendorHash uint, vendorName string, sales []bungie.ShaderSale) []ShaderAlert {
	var alerts []ShaderAlert

	for _, sale := range sales {
		if !s.OwnedShaders[sale.ItemHash] {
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

// RunCheck performs the full end-to-end scout cycle:
//  1. Search player by global name to get membership ID + type.
//  2. Get profile with inventory components.
//  3. Extract owned shaders from the profile.
//  4. Pick a character ID (first available).
//  5. For each configured vendor, fetch sales and compare against owned shaders.
//  6. Return all alerts for shaders the player does not own.
func RunCheck(s *Scout, cfg *config.Config) ([]ShaderAlert, error) {
	// Search player to get membership ID + type.
	player, err := bungie.SearchPlayer(s.Client, cfg.Destiny.GlobalName)
	if err != nil {
		return nil, fmt.Errorf("search player: %w", err)
	}

	// Get profile with inventory components.
	profileData, err := bungie.GetProfile(s.Client, player.MembershipID, player.MembershipType)
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}

	// Extract owned shaders.
	// Note: Requires a pre-populated set of known shader item hashes.
	// TODO: Fetch shader hashes from manifest or use a hardcoded list.
	ownedShaders := bungie.ExtractOwnedShaders(profileData, nil)
	s.OwnedShaders = ownedShaders

	// Pick a character ID (first available).
	if len(profileData.CharacterIDs) == 0 {
		return nil, fmt.Errorf("no characters found for membership %d", player.MembershipID)
	}
	characterID := fmt.Sprintf("%d", profileData.CharacterIDs[0])

	// For each configured vendor, fetch sales and compare.
	var allAlerts []ShaderAlert
	for _, vendorHash := range cfg.Vendors.Hashes {
		vendorData, err := bungie.GetVendorSales(s.Client, player.MembershipID, player.MembershipType, characterID, vendorHash)
		if err != nil {
			return nil, fmt.Errorf("get vendor sales for hash %d: %w", vendorHash, err)
		}

		shaderSales := bungie.ExtractShaderSales(vendorData)
		vendorName := fmt.Sprintf("Vendor %d", vendorHash)
		alerts := CheckVendor(s, vendorHash, vendorName, shaderSales)
		allAlerts = append(allAlerts, alerts...)
	}

	return allAlerts, nil
}
