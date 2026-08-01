# Work 17: Bungie API — GetProfile + Inventory Extraction

**Goal**: Fetch the user's Destiny 2 profile, character IDs, and inventory items.

**File**: `internal/bungie/profile.go`

**Tasks**:
1. Define minimal structs for the profile response components:
   - `DestinyProfileComponent` — maps component IDs to their data
   - `DestinyProfileInstance` — contains `Profile` and `CharacterIds`
   - `DestinyInventoryComponent` — contains `Items` map
   - `DestinyInventoryItem` — contains `ItemHash`, `ItemCategoryHashes`, `Quantity`
2. Implement `GetProfile(client *Client, membershipID uint64, membershipType uint) (*ProfileData, error)`:
   - Calls `GET /Destiny2/{membershipType}/Profile/{membershipId}/`
   - Query params: `components=100,101,102,105` (Profiles, ProfileInventories, CharacterProfiles, CharacterInventories)
   - Parses response into structured data
3. Define `ProfileData` struct containing:
   - `CharacterIDs []string`
   - `ProfileItems map[uint64]*DestinyInventoryItem`
   - `CharacterItems map[string]map[uint64]*DestinyInventoryItem` (character ID → items)

**Done when**: Profile data including character IDs and all inventory items is extracted.
