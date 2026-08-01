# Work 19: Bungie API — GetVendor Sales

**Goal**: Fetch vendor sales data for a specific vendor (e.g., Ada).

**File**: `internal/bungie/vendor.go`

**Tasks**:
1. Define structs:
   - `DestinyVendorSalesComponent` — contains `Sales` map of sale entries
   - `DestinyVendorSaleEntry` — contains `ItemHash`, `Costs` (slice of `DestinyCostEntry`)
   - `DestinyCostEntry` — contains `ItemHash`, `Quantity`
   - `VendorData` — contains `Sales map[uint64]*DestinyVendorSaleEntry`
2. Implement `GetVendorSales(client *Client, membershipID uint64, membershipType uint, characterID string, vendorHash uint) (*VendorData, error)`:
   - Calls `GET /Destiny2/{membershipType}/Profile/{membershipId}/Character/{characterId}/Vendors/{vendorHash}/`
   - Query params: `components=200,201` (Vendors, VendorSales)
   - Parses response into `VendorData`

**Done when**: Vendor sales data is fetched and structured for a given vendor and character.
