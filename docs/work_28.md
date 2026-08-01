# Work 28: main.go — Full Run Cycle + Exit Codes

**Goal**: Wire the complete execution flow: scout check → Discord notify → exit with proper codes.

**File**: `main.go`

**Tasks**:
1. After OAuth, create Discord notifier:
   - `discord.NewNotifier(cfg.Discord.Token, cfg.Discord.ChannelID)`
   - Defer `notifier.Close()`
2. Create Scout and run check:
   - `scout.NewScout(client, ...)`
   - `alerts, err := scout.RunCheck(...)`
   - If error, log it, exit with code 3 (Bungie API error)
3. If alerts found:
   - `notifier.Send(alerts)`
   - If Discord error, log it (don't crash)
4. Exit codes:
   - 0 — success (even if no shaders found)
   - 1 — config error
   - 2 — OAuth error
   - 3 — Bungie API error
   - 4 — Discord error

**Done when**: Full end-to-end flow works: config → auth → scout → notify → exit.
