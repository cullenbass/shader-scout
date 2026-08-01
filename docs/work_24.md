# Work 24: Discord — Embed Message Construction

**Goal**: Build a Discord embed message from a list of shader alerts.

**File**: `internal/discord/message.go`

**Tasks**:
1. Implement `buildEmbed(alerts []scout.ShaderAlert) *discordgo.MessageEmbed`:
   - Title: "New Shaders Available at Ada!" (use vendor name from alerts)
   - Color: A nice accent color (e.g., gold/amber for Bright Dust theme)
   - Fields: One field per shader:
     - Name: shader display name
     - Value: cost description (e.g., "25 Bright Dust")
     - Inline: true
   - Footer: Timestamp of check + "Shader Scout"
   - If no alerts, return nil

**Done when**: A properly formatted Discord embed is constructed from shader alerts.
