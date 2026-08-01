# Shader Scout — Implementation Plan

## What It Does

A Go program that runs as a single-shot command. It checks Bungie's Destiny 2 API to see if any shaders the user doesn't own are currently for sale at Ada (or other vendors that sell shaders for Bright Dust). When it finds one, it sends a Discord notification via a bot, then exits. Scheduling is handled externally by cron.

## External Dependencies

| Dependency | Purpose |
|---|---|
| `github.com/bwmarrin/discordgo` | Discord bot — sending messages to a configured channel |
| `github.com/pelletier/go-toml/v2` | TOML config file parsing |
| **No other third-party deps** | Everything else is stdlib: `net/http`, `net/http/cookiejar`, `crypto/rand`, `encoding/json`, `time`, `os`, `io`, `fmt`, `log/slog`, `os/exec`, `runtime` |

We avoid any YAML dependency entirely — the README mentions YAML but TOML is strictly better for config files and is what we're using per the dependency constraint.

---

## Module Layout

```
shader-scout/
├── main.go                      # Entry point — wires everything together
├── internal/
│   ├── config/
│   │   ├── config.go            # TOML config struct, load/save, validation
│   │   └── oauth.go             # OAuth credential struct + persistence
│   ├── bungie/
│   │   ├── client.go            # HTTP client, API key header, rate-limit handling
│   │   ├── oauth.go             # OAuth2 authorization flow (browser open, callback server, token exchange, refresh)
│   │   ├── profile.go           # GetProfile, GetCharacter, inventory extraction
│   │   ├── vendor.go            # GetVendor, vendor sales extraction
│   │   ├── manifest.go          # GetDestinyManifest, entity definition lookups
│   │   └── types.go             # Bungie API response types (minimal — only what we need)
│   ├── discord/
│   │   ├── notifier.go          # Discord bot client, message sending
│   │   └── message.go           # Embed construction for shader notifications
│   ├── scheduler/
│   │   └── scheduler.go         # Time-based scheduler — fires at 1 PM EST daily
│   └── scout/
│       └── scout.go             # Core logic: compare vendor shaders vs owned shaders, produce alerts
├── go.mod
├── go.sum
├── README.md
└── PLAN.md
```

**Why `internal/`**: Everything is private to this module. No one else imports our code, and we don't need public packages. This is a single binary application.

**Why `main.go` in root**: Keeps `go build` and `go run .` working from the project root. `main.go` stays thin — it only parses flags, loads config, and calls the app's `Run()`.

---

## Logical Blocks

### 1. Configuration

**What**: Load and save a TOML config file (`config.toml` in the working directory).

**What it stores**:
- `bungie.api_key` — the Bungie API key (required)
- `bungie.client_id` — OAuth client ID from Bungie's app portal (required)
- `bungie.client_secret` — OAuth client secret (required for confidential client, needed for refresh tokens)
- `bungie.oauth_access_token` — current OAuth access token (populated after first auth)
- `bungie.oauth_refresh_token` — current OAuth refresh token
- `bungie.oauth_token_expires_at` — Unix timestamp of when the access token expires
- `bungie.membership_id` — Bungie membership ID of the authenticated user (from OAuth token response)
- `discord.token` — Discord bot token (required)
- `discord.channel_id` — Discord channel ID to post notifications to (required)
- `destiny.global_name` — The user's Destiny 2 global name (e.g., "Player#1234") — used to look up their Destiny profile

**How**:
- On startup, `config.Load()` reads `config.toml` from the working directory.
- If the file doesn't exist, it creates a template with empty/placeholder values and instructs the user to fill it in.
- If OAuth fields are empty, the app enters the OAuth flow (see Block 3).
- After OAuth completes, `config.Save()` writes the tokens back.
- After every token refresh, `config.Save()` persists the new tokens.

**Validation**: On load, verify that all required fields are present. Missing fields produce a clear error message listing what's needed.

### 2. Discord Notifier

**What**: Connect to Discord as a bot and send formatted embed messages to a configured channel.

**How**:
- Uses `discordgo` to create a bot session with the configured token.
- On startup, verify the bot can see the configured channel (open connection, fetch channel info).
- When `Notify(shaders []ShaderAlert)` is called, construct a Discord embed:
  - Title: "New shaders available at Ada!" (or vendor name)
  - Fields: One field per shader with name and cost
  - Footer: Timestamp of when the check ran
- If multiple shaders are found, batch them into a single message.
- If no shaders are found, send nothing.
- Handle Discord API errors gracefully (log and continue — Discord issues shouldn't crash the scheduler).

**Design note**: We don't need to stay connected to Discord 24/7. We can open a connection, send the message, and close it. Or we can stay connected — either works. Staying connected is simpler with `discordgo` since it manages the gateway. We'll stay connected for simplicity.

### 3. Bungie OAuth Flow

**What**: On first run (when no OAuth tokens exist in config), authenticate the user with Bungie's OAuth 2.0.

**How** (Authorization Code grant, confidential client):

1. Generate a random `state` string (16+ bytes, hex-encoded) for CSRF protection.
2. Open the user's default browser to:
   ```
   https://www.bungie.net/en/OAuth/Authorize?client_id=<CLIENT_ID>&response_type=code&state=<STATE>
   ```
3. Start a temporary HTTP listener on `localhost` (random high port) to receive the callback.
4. Bungie redirects the user's browser to `http://localhost:<PORT>?code=<AUTH_CODE>&state=<STATE>`.
5. Verify the `state` matches. Extract the `code`.
6. Exchange the code for tokens via POST to `https://www.bungie.net/platform/app/oauth/token/`:
   - Body: `grant_type=authorization_code&code=<AUTH_CODE>`
   - Headers: `Authorization: Basic <base64(client_id:client_secret)>`
   - Response includes: `access_token`, `refresh_token`, `expires_in`, `refresh_expires_in`, `membership_id`
7. Save tokens + membership_id to config.
8. Stop the temp HTTP listener.

**Token refresh**: Before every Bungie API call, check if the access token is expired (or expiring within 5 minutes). If so, refresh it:
- POST to `https://www.bungie.net/platform/app/oauth/token/`
- Body: `grant_type=refresh_token&refresh_token=<REFRESH_TOKEN>`
- Headers: `Authorization: Basic <base64(client_id:client_secret)>`
- Save new tokens to config.

**Headers for authenticated requests**:
- `Authorization: Bearer <access_token>`
- `X-API-Key: <api_key>`

**How to open browser**: Use `runtime.GOOS` to pick the right command:
- macOS: `open <url>`
- Linux: `xdg-open <url>`
- Windows: `start <url>`

If the command fails, print the URL so the user can copy-paste it.

### 4. Bungie API Client

**What**: HTTP client for all Bungie API calls. Handles API key header, OAuth token attachment, and basic error handling.

**How**:
- Wraps `http.Client` with a custom `Transport` or request interceptor that adds `X-API-Key` to every request.
- Authenticated endpoints also get `Authorization: Bearer <token>`.
- All responses are wrapped in Bungie's standard envelope:
  ```json
  {
    "Response": { ... actual data ... },
    "ErrorCode": 1,
    "ThrottleSeconds": 0,
    "ErrorStatus": "Success",
    "Message": "Ok",
    "MessageData": {},
    "DetailedErrorTrace": null
  }
  ```
- Check `ErrorCode` on every response. Non-success codes produce errors.
- If `ThrottleSeconds > 0`, sleep for that duration and retry once.

**Key endpoints we use**:

| Endpoint | Auth | Purpose |
|---|---|---|
| `GET /Destiny2/Manifest/` | API key only | Get manifest version and download URL |
| `GET /Destiny2/Manifest/{entityType}/{hash}/` | API key only | Fetch a single entity definition (e.g., a vendor or item definition) |
| `POST /Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/` | API key only | Look up Destiny membership by global name |
| `GET /Destiny2/{membershipType}/Profile/{membershipId}/` | OAuth | Get profile + character IDs + profile inventory |
| `GET /Destiny2/{membershipType}/Profile/{membershipId}/Character/{characterId}/Vendors/{vendorHash}/` | OAuth | Get vendor sales for a specific vendor |

**Component types** (passed as `components` query param):
- `Profiles` (100) — profile info including character IDs
- `CharacterProfiles` (102) — character summaries
- `CharacterInventories` (105) — character inventory items
- `ProfileInventories` (101) — profile-level inventory (vault)
- `Vendors` (200) — vendor base info
- `VendorSales` (201) — items the vendor is selling

### 5. Shader Detection Logic

**What**: The core business logic. Compare what shaders are for sale against what the user owns.

**How**:

**Step 1 — Identify the user's Destiny profile**:
- Parse the configured `global_name` into display name and tag (e.g., "Player#1234" → name="Player", tag=1234).
- Call `SearchDestinyPlayerByBungieName` with membershipType=0 (All) to get the user's Bungie membership ID and platform membership type.
- Use the returned `membershipId` and `membershipType` for all subsequent calls.

**Step 2 — Get owned shaders**:
- Call `GetProfile` with components `Profiles,ProfileInventories,CharacterProfiles,CharacterInventories`.
- Extract the profile's `characterIds`.
- From `profileInventories.items` and each character's `characterInventories.items`, collect all items where `itemCategoryHashes` includes the shader category hash.
- **Shader category hash**: Shaders in Destiny 2 have `itemType` = `Material` (enum value 7) and `itemSubType` = `Shader`. The item category hash for shaders is `255991429` (this is the well-known "Shader" category hash). We can verify this by checking the manifest's `DestinyItemCategoryDefinition` for the entry with `grantDestinyItemType` = Material and `grantDestinySubType` = Shader.
- Build a `map[uint32]bool` of owned shader hashes (keyed by `itemHash`).

**Step 3 — Get vendor shader sales**:
- We need the vendor hash for Ada. Ada's vendor hash is `2796748885` (well-known constant). We can also discover it dynamically from the manifest's `DestinyVendorDefinition` by looking for the vendor with `vendorIdentifier` = "Ada" or `displayProperties.name` containing "Ada".
- For each character, call `GetVendor` with vendor hash for Ada, components `Vendors,VendorSales`.
- From the vendor sales, filter items where the `itemHash` corresponds to a shader (check against the shader category, or check the item definition's `itemCategoryHashes`).
- For each shader for sale that the user doesn't own, record: shader name, cost, vendor name.

**Step 4 — Cross-reference**:
- For each shader for sale: if `ownedShaders[saleItem.itemHash]` is false, it's an alert.
- Collect all alerts and pass to the Discord notifier.

**Step 5 — Handle multiple vendors** (future-proofing):
- The README mentions "Ada or available for bright dust." Ada sells shaders for Bright Dust. The design should support checking multiple vendors. We'll start with Ada (vendor hash `2796748885`) but structure the code to accept a list of vendor hashes.
- Other vendors that sell shaders for Bright Dust include the Shaxx vendor during certain events. We can add these as configurable vendor hashes in the TOML.

**Performance note**: We only need to check one character (the one with the highest light level, or the most recently played). The profile call gives us all character IDs; pick the first one (or the one with the latest `dateLastPlayed`).

### 6. Execution Model

**What**: Run the shader check once, then exit. Cron handles scheduling.

**How**:
- The program runs a single check cycle on each invocation: refresh token if needed → get profile → get vendor → compare → notify → exit.
- Exit code 0 on success (even if no shaders found), non-zero on errors.
- This makes it a drop-in replacement for a cron job — no daemon, no background process.
- Cron example (daily at 1 PM EST):
  ```
  0 13 * * * /path/to/shader-scout
  ```

**Flags**:
- `--config` (optional): Path to config file (default: `./config.toml`)

### 7. Main Entry Point

**What**: `main.go` — wires everything together.

**Flow**:
1. Load config. If missing, print instructions and exit.
2. If OAuth tokens are missing, run the OAuth flow. Save tokens.
3. If `--auth-only` flag: exit after auth (useful for initial setup).
4. Start the Discord bot (connect, verify channel).
5. Run the scout cycle: refresh token → get profile → get vendor → compare → notify.
6. Close Discord connection. Exit.

**Exit codes**:
- `0` — check completed successfully (even if no shaders found)
- `1` — configuration error
- `2` — OAuth error
- `3` — Bungie API error
- `4` — Discord error

**Flags**:
- `--config` (optional): Path to config file (default: `./config.toml`)
- `--auth-only` (bool): Run OAuth flow and exit (useful for initial setup)

---

## Data Flow

```
┌─────────────┐     ┌──────────────┐     ┌──────────────┐     ┌─────────────┐
│   Config    │────▶│   Bungie     │────▶│   Scout      │────▶│   Discord   │
│  (TOML)     │     │   API        │     │  (compare)   │     │  (notify)   │
└─────────────┘     └──────────────┘     └──────────────┘     └─────────────┘
       │                    │                    │                    │
       │              OAuth flow             owned shaders          embed message
       │              token refresh          vs vendor sales        to channel
       │                    │
       │              profile + chars
       │              vendor sales
       │
   persistence
```

---

## Error Handling Strategy

- **Config errors**: Fatal — print clear message, exit.
- **OAuth errors**: Fatal on first auth (user must fix). Non-fatal on refresh (retry next cycle).
- **Bungie API errors**: Log and skip the cycle. Don't crash. If rate-limited, wait and retry.
- **Discord errors**: Log and continue. Discord issues shouldn't prevent future checks.
- **Network errors**: Log and skip the cycle. The scheduler will try again tomorrow.

---

## Config File Format (TOML)

```toml
[bungie]
api_key = "your-bungie-api-key"
client_id = 12345
client_secret = "your-client-secret"
# OAuth fields — populated automatically after first auth
# oauth_access_token = ""
# oauth_refresh_token = ""
# oauth_token_expires_at = 0
# membership_id = 0

[discord]
token = "your-discord-bot-token"
channel_id = 123456789012345678

[destiny]
global_name = "Player#1234"

[vendors]
# Vendor hashes to check (Ada by default)
# Add more vendors here as needed
hashes = [2796748885]
```

---

## Implementation Order

1. **Config** — struct, load/save TOML, validation
2. **Bungie client** — HTTP client, API key header, Bungie response envelope
3. **Bungie OAuth** — browser open, callback server, token exchange, refresh
4. **Bungie profile** — GetProfile, extract character IDs and owned items
5. **Bungie vendor** — GetVendor, extract shader sales
6. **Scout logic** — compare owned vs available, produce alerts
7. **Discord notifier** — bot connection, embed messages
8. **Main** — wire everything, flags, exit codes

---

## Known Constants

| Constant | Value | Notes |
|---|---|---|
| Shader item category hash | `255991429` | Well-known Destiny 2 shader category |
| Ada vendor hash | `2796748885` | The primary vendor for Bright Dust shaders |
| Bungie API base URL | `https://www.bungie.net/Platform` | All API calls go here |
| OAuth authorize URL | `https://www.bungie.net/en/OAuth/Authorize` | Browser opens here |
| OAuth token URL | `https://www.bungie.net/platform/app/oauth/token/` | Token exchange/refresh |
| OAuth scope | `ReadDestinyInventoryAndVault` | Required for inventory + vendor data |
| Bungie membership type "All" | `0` | Used in SearchDestinyPlayerByBungieName |

These constants should be defined in `bungie/types.go` or a `bungie/constants.go` file.

---

## Open Questions / Decisions

1. **Which character to check?** Shaders are account-wide in Destiny 2 (they go to the profile/vault, not character-specific). We'll check the profile-level inventory (`ProfileInventories`) which covers the vault. This is the right place since shaders are consumable materials stored at the profile level.

2. **Deduplication**: Should we avoid notifying about the same shader if it was already notified yesterday? The README doesn't mention this. We'll skip deduplication for now — if a shader is available and the user doesn't own it, we notify. Simple and correct.

3. **Multiple Discord messages or one batch?** One embed per check cycle. If 3 shaders are available, they go into one message with 3 fields.

4. **Config file location**: Working directory. Simple. No platform-specific config directories.

5. **Logging**: Use `log/slog` (stdlib). Log to stderr. Cron can capture output.

6. **Cron scheduling**: The user sets up their own cron job. Example for daily at 1 PM EST:
   ```
   0 13 * * * /path/to/shader-scout --config /path/to/config.toml
   ```
