# Endpoint Remediation — Fix Record

**Date:** 2025-08-01  
**Spec validated against:** `bungie-openapi-2.json` (v2.21.9, OpenAPI 3.0.0)  
**Source of truth for fixes:** Bungie OpenAPI spec + FINDINGS.md + REMEDIATION.md + code review  
**Build status:** `go build ./...` ✅ · `go vet ./...` ✅ · `go test ./...` ✅  

---

## Summary of All Fixes

| # | Issue | File(s) | Severity → Fixed |
|---|---|---|---|
| 1 | Success check uses `ErrorCode != 0`; spec says Success=1 | `client.go`, `profile.go` | Critical ✅ |
| 2 | SearchPlayer: wrong Content-Type (form → JSON), wrong body fields, wrong membershipType (0 → -1), missing trailing slash | `profile.go` | High ✅ |
| 3 | GetProfile: wrong component IDs (101→102, 102→200, 105→201); character inventories silently missing | `types.go`, `profile.go` | High ✅ |
| 4 | GetVendorSales: wrong component IDs (200,201 → 400,402); response shape (flat map → data/privacy/disabled wrapper) | `types.go`, `vendor.go` | Critical ✅ |
| 5 | Membership type constants wrong (All=0→-1, BungieNet=1→254, Xbox=3→1) | `types.go` | Medium ✅ |
| 6 | Shader filtering non-functional: ExtractOwnedShaders passed nil; ExtractShaderSales didn't filter | `profile.go`, `vendor.go`, `scout.go` | High ✅ |
| 7 | No manifest lookup for item definitions (needed to identify shaders via itemCategoryHashes) | `manifest.go` (new), `scout.go` | High ✅ |
| 8 | Discord Config test used `ChannelID` instead of `UserID` | `config_test.go` | Low ✅ |
| 9 | `formatCosts` only returned first cost; embed title assumed single vendor | `message.go` | Low ✅ |
| 10 | go.mod marked all deps as `// indirect` | `go.mod` | Low ✅ |

---

## Fix 1 — Bungie Success Check (Critical)

**Problem:** Bungie's envelope returns `"ErrorCode": 1` (`CommonSuccess`) on every successful response. The code checked `ErrorCode != 0`, treating every successful call as an error.

**Spec evidence:** `bungie-openapi-2.json` → `Exceptions.PlatformErrorCodes` → `x-enum-values`: `{numericValue: 0, identifier: "None"}`, `{numericValue: 1, identifier: "Success"}`.

**Fix:**
- `internal/bungie/client.go` — `execute()`: changed `if bungieResp.ErrorCode != 0` → `if bungieResp.ErrorCode != 1`, removed redundant `(errorCode=%d)` duplication.
- `internal/bungie/client.go` — updated doc comment from "non-zero ErrorCode" → "any ErrorCode other than 1 (CommonSuccess)".
- `internal/bungie/profile.go` — `SearchPlayer()`: same `!= 0` → `!= 1` change.

---

## Fix 2 — SearchPlayer: JSON Body, All=-1, Trailing Slash (High)

**Spec:** `POST /Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/`
- **Required** `application/json` body, schema `User.ExactSearchRequest`: `{"displayName": "<string>", "displayNameCode": <int16>}`
- Path param `membershipType` — "All" = **-1** (0 = "None", only valid for searching is -1)

**Problem (code):**
- Sent `application/x-www-form-urlencoded` with body `formData=membershipType:0&membershipName:<name>#<tag>`
- Used `MembershipTypeAll = 0` (spec: All = -1)
- URL path missing trailing slash: `/Destiny2/SearchDestinyPlayerByBungieName/0`

**Fix (`internal/bungie/profile.go` `SearchPlayer()`):**
- Build JSON body via `json.Marshal(map[string]any{"displayName": name, "displayNameCode": tag})`
- Set `Content-Type: application/json`
- Use `MembershipTypeAll` (`-1`) in URL path
- Add trailing slash: `/Destiny2/SearchDestinyPlayerByBungieName/-1/`
- Removed unused `net/url` import

---

## Fix 3 — GetProfile: Correct Component IDs (High)

**Spec:** `Destiny.DestinyComponentType` enum values:

| Requested (old) | Was labeled as | Actually is | Correct value |
|---|---|---|---|
| 100 | Profiles | Profiles | 100 ✓ |
| 101 | ProfileInventories | **VendorReceipts** | 102 |
| 102 | CharacterProfiles | **ProfileInventories** | 200 |
| 105 | CharacterInventories | **PlatformSilver** | 201 |

**Problem:** Code requested `components=100,101,102,105` — actually got Profiles, VendorReceipts, ProfileInventories, PlatformSilver. Characters (200) and CharacterInventories (201) were never requested; `CharacterItems` was always empty.

**Fix:**
- `internal/bungie/types.go`: `ComponentProfileInventories` → 102 (was 101), replaced `ComponentCharacterProfiles = 102` with `ComponentCharacters = 200`, `ComponentCharacterInventories` → 201 (was 105). `ComponentVendors` → 400, `ComponentVendorSales` → 402 (see Fix 4).
- `internal/bungie/profile.go` `GetProfile()`: requests `components=100,102,200,201`; updated doc comment.
- Updated doc comments on `DestinyCharacterComponent` ("component type 200" was "102") and `DestinyInventoryComponent` ("102 / 201" was "101 / 105").

---

## Fix 4 — GetVendorSales: Correct Components + Response Shape (Critical)

**Spec:** `GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/Character/{characterId}/Vendors/{vendorHash}/`
- Component types: **400** (Vendors), **402** (VendorSales)
- Response field `sales` is `DictionaryComponentResponseOfint32AndDestinyVendorSaleItemComponent`:
  ```json
  {"data": {"<vendorItemIndex>": {"itemHash":..., "costs":[...], ...}}, "privacy": 1, "disabled": false}
  ```

**Problem (code):**
- Requested `components=200,201` (Characters, CharacterInventories — wrong entirely)
- Parsed `sales` as a flat `map[string]*DestinyVendorSaleEntry` — unmarshaling `{"data":{...}, "privacy":1, "disabled":false}` into a map always failed because `privacy: 1` (integer) can't unmarshal into `*DestinyVendorSaleEntry`

**Fix (`internal/bungie/vendor.go`):**
- Request `components=400,402` via `ComponentVendors` and `ComponentVendorSales` constants
- Replaced `DestinyVendorSalesComponent`:
  ```go
  type DestinyVendorSalesComponent struct {
      Data     map[int32]*DestinyVendorSaleEntry `json:"data"`
      Privacy  int                               `json:"privacy"`
      Disabled bool                              `json:"disabled"`
  }
  ```
- `GetVendorSales()` reads from `(*salesResp).Data` instead of `.Sales`
- Map key is `int32` (`vendorItemIndex`), not `uint64` ("sale hash")
- Fixed `VendorData.Sales` map key type to `int32`

---

## Fix 5 — Membership Type Constants (Medium)

**Spec:** `BungieMembershipType` enum (`bungie-openapi-2.json`):

| Identifier | Numeric value |
|---|---|
| None | 0 |
| TigerXbox | 1 |
| TigerPsn | 2 |
| TigerSteam | 3 |
| BungieNext | 254 |
| All | -1 |

**Problem (code):** `MembershipTypeAll = 0` (0 is "None"), `MembershipTypeBungieNet = 1` (should be 254), `MembershipTypeXbox = 3` (should be 1).

**Fix (`internal/bungie/types.go`):**
```go
MembershipTypeAll    = -1
MembershipTypeBungieNet = 254
MembershipTypePSN    = 2
MembershipTypeXbox   = 1
MembershipTypeSteam  = 3  // added for completeness
```

---

## Fix 6 — Shader Filtering (High)

**Problem:**
- `scout.go:RunCheck()` called `ExtractOwnedShaders(profileData, nil)` — the shader hash set was always empty, so no shaders were ever identified as "owned"
- `ExtractShaderSales(vendorData)` returned **all** vendor sales as `ShaderSale` structs with name `"Shader %d"` — no filtering by shader category, every vendor item became an alert

**Fix:**
- `internal/bungie/profile.go` `ExtractOwnedShaders()`: now takes `*ManifestCache` and uses `mc.IsShader(item.ItemHash)` to identify shaders — checks `itemCategoryHashes` contains `ShaderCategoryHash` (255991429) in the manifest definition
- `internal/bungie/vendor.go` `ExtractShaderSales()`: now takes `*ManifestCache`, filters to only shader items via `mc.IsShader()`, populates `Name` from manifest `displayProperties.name`
- `internal/scout/scout.go` `RunCheck()`: creates `ManifestCache`, passes it to both extraction functions; calls `bungie.GetVendorName()` for real vendor display names

---

## Fix 7 — Manifest Cache (High, new file)

**Problem:** No `internal/bungie/manifest.go` existed despite `PLAN.md` layout specifying it. Both owned items and sale items carry only `itemHash` (no `itemCategoryHashes`) in their inventory/vendor components — the `itemCategoryHashes` field exists only on `DestinyInventoryItemDefinition` in the manifest.

**Fix (`internal/bungie/manifest.go`, new file):**
- `GET /Destiny2/Manifest/DestinyInventoryItemDefinition/{hash}/` — `Destiny2.GetDestinyEntityDefinition` in the spec
- `DestinyInventoryItemDefinition` struct (minimal: `itemHash`, `itemCategoryHashes`, `displayProperties.name`)
- `ManifestCache` struct with in-memory `map[uint32]*DestinyInventoryItemDefinition` cache
- Methods:
  - `GetItemDefinition(hash)` — fetches + caches; caches `nil` on error to avoid retries
  - `IsShader(hash)` — checks `itemCategoryHashes` for `ShaderCategoryHash` (255991429)
  - `GetItemName(hash)` — returns `displayProperties.name`

Each unique item hash is fetched at most once per process lifetime.

---

## Fix 8 — Discord Config Test (Low)

**Problem:** `internal/config/config_test.go` used `ChannelID` field and checked for `discord.channel_id` in validation errors, but the actual `DiscordConfig` struct uses `UserID` and `discord.user_id` (the notifier sends DMs, not channel messages).

**Fix:** Updated 3 test functions to use `UserID` / `discord.user_id`.

---

## Fix 9 — Discord Message Formatting (Low)

**Problem (`internal/discord/message.go`):**
- `formatCosts()` only returned `parts[0]` — only the first cost was shown (e.g., if an item costs both Bright Dust and Legendary Shards, only one was displayed)
- `buildEmbed()` title was hardcoded to `alerts[0].VendorName`, which is wrong when alerts from multiple vendors are batched into one message

**Fix:**
- `formatCosts()`: returns `strings.Join(parts, " + ")` to show all costs
- `buildEmbed()`: collects unique vendor names; single vendor → "New Shaders Available at {vendor}!", multiple → "New Shaders Available ({vendor1}, {vendor2})!"

---

## Fix 10 — Go Module Tidy (Low)

**Problem:** `go.mod` marked `discordgo` and `go-toml` as `// indirect` even though they are direct dependencies.

**Fix:** `go mod tidy` moved them to the direct `require` block. Transitive deps (`gorilla/websocket`, `golang.org/x/crypto`, `golang.org/x/sys`) remain as `// indirect`.

---

## Files Changed

| File | Action |
|---|---|
| `internal/bungie/types.go` | Fixed membership type + component constants |
| `internal/bungie/client.go` | Fixed success check (`!= 1`) + doc comment |
| `internal/bungie/profile.go` | Rewrote `SearchPlayer` (JSON body), fixed `GetProfile` components, rewrote `ExtractOwnedShaders` (manifest-based), updated doc comments, removed unused import |
| `internal/bungie/vendor.go` | Fixed `DestinyVendorSalesComponent` (data/privacy/disabled wrapper), fixed `GetVendorSales` (components 400/402, reads `.Data`), fixed `ExtractShaderSales` (manifest filtering + name lookup), added `GetVendorName`, added `DestinyVendorDefinition` |
| `internal/bungie/manifest.go` | **New file** — `ManifestCache` with `GetItemDefinition`, `IsShader`, `GetItemName` |
| `internal/scout/scout.go` | Updated `Scout` struct (added `Manifest`), `NewScout` signature, `RunCheck` (creates cache, wires manifest lookups, calls `GetVendorName`) |
| `internal/discord/message.go` | Fixed `formatCosts` (all costs), improved `buildEmbed` (multi-vendor title), added `strings` import |
| `internal/config/config_test.go` | Fixed `ChannelID` → `UserID`, `channel_id` → `user_id` |
| `main.go` | Updated `Scout` initialization to create `ManifestCache` |
| `go.mod` / `go.sum` | `go mod tidy` |

---

## What Was NOT Changed (Out of Scope)

- **Deduplication of repeated alerts** — not in original scope (PLAN.md: "skip for now")
- **Scheduler package** — PLAN.md mentions `internal/scheduler/scheduler.go` but it was never implemented; the single-shot cron model (Work 22, 28) is the actual architecture
- **Multiple-character vendor queries** — Ada vendor data is per-character; the code checks the first character. This is correct since character inventories are per-character but shaders are account-wide (stored at profile level)
