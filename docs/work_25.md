# Work 25: Discord — Send Notification

**Goal**: Send the embed message to the configured Discord channel.

**File**: `internal/discord/notifier.go`

**Tasks**:
1. Implement `Send(notifier *Notifier, alerts []scout.ShaderAlert) error`:
   - Call `buildEmbed(alerts)`
   - If embed is nil (no alerts), return nil (nothing to send)
   - Call `session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{Embed: embed})`
   - Handle and wrap errors gracefully

**Done when**: Shader alerts are sent as a formatted embed to the Discord channel.
