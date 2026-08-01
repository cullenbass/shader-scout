# Work 06: Config Validation

**Goal**: Validate that all required fields are present after loading.

**File**: `internal/config/config.go`

**Tasks**:
1. Implement `Validate() error` on `*Config`:
   - Check `Bungie.APIKey` is non-empty
   - Check `Bungie.ClientID` is non-zero
   - Check `Bungie.ClientSecret` is non-empty
   - Check `Discord.Token` is non-empty
   - Check `Discord.ChannelID` is non-empty
   - Check `Destiny.GlobalName` is non-empty
   - Check `Vendors.Hashes` is non-empty
   - Return a single error listing ALL missing fields (not just the first one)

**Done when**: `Validate()` returns a clear error listing all missing required fields.
