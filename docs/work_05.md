# Work 05: Config Template Generation

**Goal**: When no config file exists, generate a template with placeholder values and instructions.

**File**: `internal/config/config.go`

**Tasks**:
1. Implement `WriteTemplate(path string) error`:
   - Create a `Config` with placeholder/comment values:
     ```toml
     [bungie]
     api_key = "your-bungie-api-key"
     client_id = 12345
     client_secret = "your-client-secret"

     [discord]
     token = "your-discord-bot-token"
     channel_id = 123456789012345678

     [destiny]
     global_name = "Player#1234"

     [vendors]
     hashes = [2796748885]
     ```
   - Write to disk via `Save()`

**Done when**: `WriteTemplate()` produces a human-readable TOML file the user can fill in.
