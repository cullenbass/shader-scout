# Work 20: Shader Sales Extraction

**Goal**: From vendor sales data, extract which shaders are for sale and at what cost.

**File**: `internal/bungie/vendor.go`

**Tasks**:
1. Define `ShaderSale` struct:
   - `ItemHash uint32`
   - `Name string` (populated later from manifest, or placeholder)
   - `Costs []CostItem` (item hash + quantity pairs)
2. Define `CostItem` struct:
   - `ItemHash uint32`
   - `Quantity int`
3. Implement `ExtractShaderSales(vendorData *VendorData, shaderCategoryHash uint) []ShaderSale`:
   - Iterate over vendor sales entries
   - For each sale, we need to check if the item is a shader
   - Since we don't have item definitions yet, filter by checking against a known shader hash list OR defer filtering to the scout layer
   - Return all sales entries (filtering happens in scout layer using manifest or category check)

**Note**: We may need manifest lookups to know which item hashes are shaders. For now, return all sales and let the scout layer filter.

**Done when**: All vendor sales entries are extracted as `ShaderSale` structs.
