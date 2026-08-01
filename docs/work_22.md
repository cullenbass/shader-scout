# Work 22: Scout — Full Check Cycle

**Goal**: Wire the full scout cycle: search player → get profile → extract owned → get vendor → compare.

**File**: `internal/scout/scout.go`

**Tasks**:
1. Implement `RunCheck(scout *Scout, cfg *config.Config) ([]ShaderAlert, error)`:
   - Parse global name
   - Search player to get membership ID + type
   - Get profile with inventory components
   - Extract owned shaders
   - Pick a character ID (most recently played)
   - For each vendor hash in `cfg.Vendors.Hashes`:
     - Get vendor sales
     - Compare against owned shaders
     - Collect alerts
   - Return all alerts

**Done when**: `RunCheck()` performs the full end-to-end check and returns shader alerts.
