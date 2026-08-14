package bungie

import (
	"fmt"
	"net/http"
)

// DestinyCostEntry represents a single cost item in a vendor sale.
// This corresponds to Destiny.DestinyItemQuantity in the spec, but we only
// need the itemHash and quantity fields.
type DestinyCostEntry struct {
	ItemHash uint32 `json:"itemHash"`
	Quantity int    `json:"quantity"`
}

// DestinyVendorSaleEntry represents a single sale entry from a vendor.
// It maps to Destiny.Entities.Vendors.DestinyVendorSaleItemComponent in the spec.
// The JSON key in the response is the vendorItemIndex (int32), not a "sale hash".
type DestinyVendorSaleEntry struct {
	ItemHash      uint32             `json:"itemHash"`
	Costs         []DestinyCostEntry `json:"costs"`
	SaleStatus    int                `json:"saleStatus"`
	Quantity      int                `json:"quantity"`
	ApiPurchasable bool              `json:"apiPurchasable"`
}

// DestinyVendorSalesComponent wraps the vendor sales data.
// Per the spec, the "sales" field is DictionaryComponentResponseOfint32AndDestinyVendorSaleItemComponent:
// {"data": {<vendorItemIndex>: DestinyVendorSaleItemComponent}, "privacy": int, "disabled": bool}
type DestinyVendorSalesComponent struct {
	Data     map[int32]*DestinyVendorSaleEntry `json:"data"`
	Privacy  int                               `json:"privacy"`
	Disabled bool                              `json:"disabled"`
}

// DestinyVendorSalesResponse is the Response payload returned by the singular
// GET /Destiny2/.../Vendors/{vendorHash}/ endpoint. Unlike the profile-level
// responses, the sales component is NESTED under "sales" (the top-level
// Response object also contains "vendor", "categories", "currencyLookups",
// and "stringVariables"). We only need the sales component here.
type DestinyVendorSalesResponse struct {
	Sales *DestinyVendorSalesComponent `json:"sales"`
}

// VendorData contains extracted sales data from a vendor.
type VendorData struct {
	Sales map[int32]*DestinyVendorSaleEntry
}

// CostItem represents a single cost component for a vendor sale.
type CostItem struct {
	ItemHash uint32
	Quantity int
}

// ShaderSale represents a shader available for purchase from a vendor.
// Name is populated from the manifest lookup.
type ShaderSale struct {
	ItemHash uint32
	Name     string
	Costs    []CostItem
}

// ExtractShaderSales converts vendor sales data into ShaderSale structs,
// filtering to only items that are shaders (identified via the manifest cache).
// The name field is populated from the item definition's display properties.
func ExtractShaderSales(vendorData *VendorData, mc *ManifestCache) []ShaderSale {
	var sales []ShaderSale

	for _, entry := range vendorData.Sales {
		if entry == nil {
			continue
		}

		// Only include items that are shaders.
		if !mc.IsShader(entry.ItemHash) {
			continue
		}

		costs := make([]CostItem, len(entry.Costs))
		for i, c := range entry.Costs {
			costs[i] = CostItem{
				ItemHash: c.ItemHash,
				Quantity: c.Quantity,
			}
		}

		name := mc.GetItemName(entry.ItemHash)
		sales = append(sales, ShaderSale{
			ItemHash: entry.ItemHash,
			Name:     name,
			Costs:    costs,
		})
	}

	return sales
}

// GetVendorSales fetches vendor sales data for a specific vendor and character.
// It calls GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/Character/{characterId}/Vendors/{vendorHash}/
// with components=400,402 (Vendors, VendorSales).
func GetVendorSales(c *Client, membershipID int64, membershipType int, characterID string, vendorHash uint) (*VendorData, error) {
	endpointURL := fmt.Sprintf("%s/Destiny2/%d/Profile/%d/Character/%s/Vendors/%d/?components=%d,%d",
		BaseURL, membershipType, membershipID, characterID, vendorHash,
		ComponentVendors, ComponentVendorSales)

	salesResp, err := execute[DestinyVendorSalesResponse](c, http.MethodGet, endpointURL)
	if err != nil {
		return nil, fmt.Errorf("get vendor sales: %w", err)
	}

	vendorData := &VendorData{
		Sales: make(map[int32]*DestinyVendorSaleEntry),
	}

	if salesResp.Sales == nil || salesResp.Sales.Data == nil {
		return vendorData, nil
	}
	for vendorItemIndex, entry := range salesResp.Sales.Data {
		vendorData.Sales[vendorItemIndex] = entry
	}

	return vendorData, nil
}

// vendorIdentifierDisplayNames maps known vendor identifiers (from the manifest's
// vendorIdentifier field) to friendly display names. Some vendors — e.g. the
// Eververse bright dust rotator — have an empty displayProperties.name, so we
// fall back to this mapping.
var vendorIdentifierDisplayNames = map[string]string{
	"EVERVERSE_BRIGHT_DUST_ROTATOR_LEGENDARY_SHADERS": "Eververse Bright Dust Shaders",
}

// GetVendorName looks up the vendor's display name from the manifest.
// Falls back to "Vendor {hash}" if the definition cannot be found.
func GetVendorName(c *Client, vendorHash uint) string {
	endpointURL := fmt.Sprintf("%s/Destiny2/Manifest/DestinyVendorDefinition/%d/",
		BaseURL, vendorHash)

	vendorDef, err := execute[DestinyVendorDefinition](c, http.MethodGet, endpointURL)
	if err != nil || vendorDef == nil {
		return fmt.Sprintf("Vendor %d", vendorHash)
	}

	if name := vendorDef.DisplayProperties.Name; name != "" {
		return name
	}
	if name, ok := vendorIdentifierDisplayNames[vendorDef.VendorIdentifier]; ok {
		return name
	}
	return fmt.Sprintf("Vendor %d", vendorHash)
}

// DestinyVendorDefinition is a minimal subset of the vendor manifest definition.
// Note: the live API returns the display name under displayProperties.name;
// there is no top-level "displayName" field. Some vendors have an empty name
// but a stable vendorIdentifier (e.g. EVERVERSE_BRIGHT_DUST_ROTATOR_...).
type DestinyVendorDefinition struct {
	DisplayProperties DestinyDisplayProperties `json:"displayProperties"`
	VendorIdentifier  string                   `json:"vendorIdentifier"`
}
