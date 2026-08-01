# Work 21: Scout Core Logic — Compare Owned vs Available

**Goal**: Compare owned shaders against vendor shader sales and produce alerts.

**File**: `internal/scout/scout.go`

**Tasks**:
1. Define `ShaderAlert` struct:
   - `ItemHash uint32`
   - `Name string`
   - `Costs []bungie.CostItem`
   - `VendorName string`
2. Define `Scout` struct:
   - `Client *bungie.Client`
   - `OwnedShaders map[uint32]bool`
3. Implement `NewScout(client *bungie.Client, ownedShaders map[uint32]bool) *Scout`
4. Implement `CheckVendor(scout *Scout, vendorHash uint, vendorName string, sales []bungie.ShaderSale) []ShaderAlert`:
   - For each sale in `sales`:
     - If `!scout.OwnedShaders[sale.ItemHash]`, create a `ShaderAlert`
   - Return slice of alerts

**Done when**: Owned shaders are compared against vendor sales, producing a list of alerts for missing shaders.
