# Work 03: Config Load Function

**Goal**: Read `config.toml` from disk and deserialize into the `Config` struct.

**File**: `internal/config/config.go`

**Dependencies**: Add `github.com/pelletier/go-toml/v2` via `go get`.

**Tasks**:
1. Implement `Load(path string) (*Config, error)`:
   - Read file with `os.ReadFile`
   - If `os.IsNotExist`, return a distinct error (e.g., `ErrConfigNotFound`) so caller knows to generate a template
   - Decode TOML with `go-toml/v2`
   - Return the populated `*Config`

**Done when**: `Load()` reads a valid TOML file and returns a populated `Config`, or returns appropriate errors.
