# Work 01: Project Scaffolding

**Goal**: Create `go.mod` and the full directory structure.

**Tasks**:
1. Run `go mod init shader-scout`
2. Create all directories:
   ```
   internal/config/
   internal/bungie/
   internal/discord/
   internal/scout/
   ```
3. Create empty placeholder files for each package so `go build` passes:
   - `internal/config/config.go`
   - `internal/config/oauth.go`
   - `internal/bungie/client.go`
   - `internal/bungie/oauth.go`
   - `internal/bungie/profile.go`
   - `internal/bungie/vendor.go`
   - `internal/bungie/types.go`
   - `internal/discord/notifier.go`
   - `internal/discord/message.go`
   - `internal/scout/scout.go`
   - `main.go`

**Done when**: `go build ./...` succeeds with all empty packages.
