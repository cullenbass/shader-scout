package bungie

import (
	"fmt"
	"net/http"
	"strconv"
)

// DestinyCostEntry represents a single cost item in a vendor sale.
type DestinyCostEntry struct {
	ItemHash uint32 `json:"itemHash"`
	Quantity int    `json:"quantity"`
}

// DestinyVendorSaleEntry represents a single sale entry from a vendor.
type DestinyVendorSaleEntry struct {
	ItemHash uint32            `json:"itemHash"`
	Costs    []DestinyCostEntry `json:"costs"`
}

// DestinyVendorSalesComponent holds the raw vendor sales data keyed by sale hash.
type DestinyVendorSalesComponent struct {
	Sales map[string]*DestinyVendorSaleEntry `json:"Sales"`
}

// VendorData contains extracted sales data from a vendor.
type VendorData struct {
	Sales map[uint64]*DestinyVendorSaleEntry
}

// CostItem represents a single cost component for a vendor sale.
type CostItem struct {
	ItemHash uint32
	Quantity int
}

// ShaderSale represents a shader available for purchase from a vendor.
// Name is a placeholder populated later from manifest lookups.
type ShaderSale struct {
	ItemHash uint32
	Name     string
	Costs    []CostItem
}

// ExtractShaderSales converts vendor sales data into ShaderSale structs.
// It returns all sales entries; the caller (scout layer) is responsible for
// filtering by shader category using manifest data or known shader hashes.
func ExtractShaderSales(vendorData *VendorData) []ShaderSale {
	var sales []ShaderSale

	for _, entry := range vendorData.Sales {
		costs := make([]CostItem, len(entry.Costs))
		for i, c := range entry.Costs {
			costs[i] = CostItem{
				ItemHash: c.ItemHash,
				Quantity: c.Quantity,
			}
		}

		sales = append(sales, ShaderSale{
			ItemHash: entry.ItemHash,
			Name:     fmt.Sprintf("Shader %d", entry.ItemHash),
			Costs:    costs,
		})
	}

	return sales
}

// GetVendorSales fetches vendor sales data for a specific vendor and character.
// It calls GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/Character/{characterId}/Vendors/{vendorHash}/
// with components=200,201 (Vendors, VendorSales).
func GetVendorSales(c *Client, membershipID int64, membershipType int, characterID string, vendorHash uint) (*VendorData, error) {
	url := fmt.Sprintf("%s/Destiny2/%d/Profile/%d/Character/%s/Vendors/%d/?components=200,201",
		BaseURL, membershipType, membershipID, characterID, vendorHash)

	salesResp, err := execute[*DestinyVendorSalesComponent](c, http.MethodGet, url)
	if err != nil {
		return nil, fmt.Errorf("get vendor sales: %w", err)
	}

	vendorData := &VendorData{
		Sales: make(map[uint64]*DestinyVendorSaleEntry),
	}

	for saleHash, entry := range (*salesResp).Sales {
		hash, err := strconv.ParseUint(saleHash, 10, 64)
		if err != nil {
			continue
		}
		vendorData.Sales[hash] = entry
	}

	return vendorData, nil
}
