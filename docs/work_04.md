# Work 04: Config Save Function

**Goal**: Write the `Config` struct back to `config.toml` on disk.

**File**: `internal/config/config.go`

**Tasks**:
1. Implement `Save(path string, cfg *Config) error`:
   - Encode `Config` to TOML bytes using `go-toml/v2`
   - Write to file with `os.WriteFile` (mode 0600 — contains secrets)

**Done when**: `Save()` writes a valid TOML file that `Load()` can read back.
