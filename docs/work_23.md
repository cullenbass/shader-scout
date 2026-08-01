# Work 23: Discord — Bot Connection

**Goal**: Connect to Discord as a bot and verify channel access.

**File**: `internal/discord/notifier.go`

**Dependencies**: Add `github.com/bwmarrin/discordgo` via `go get`.

**Tasks**:
1. Define `Notifier` struct:
   - `session *discordgo.Session`
   - `channelID string`
2. Implement `NewNotifier(token, channelID string) (*Notifier, error)`:
   - Creates `discordgo.New(token)`
   - Opens WebSocket connection
   - Fetches channel info to verify bot can see it
   - Returns error if channel is inaccessible
3. Implement `Close()` method on `Notifier`

**Done when**: Bot connects to Discord and verifies channel access.
