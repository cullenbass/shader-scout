# Work 18: Owned Shader Extraction

**Goal**: From the profile data, extract a set of owned shader item hashes.

**File**: `internal/bungie/profile.go`

**Tasks**:
1. Implement `ExtractOwnedShaders(profileData *ProfileData) map[uint32]bool`:
   - Iterate over `ProfileData.ProfileItems` (profile-level / vault inventory)
   - For each item, check if `ItemCategoryHashes` contains `ShaderCategoryHash` (255991429)
   - If yes, add `ItemHash` to the result map
   - Also check character-level inventories (though shaders are profile-level, be thorough)
   - Return the map of owned shader hashes

**Done when**: A map of owned shader item hashes is produced from profile data.
