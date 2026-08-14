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

---

## Addendum (2026-08-13) — Live API 500 (Error 1622 DestinyInvalidRequest)

**Symptom:** `go run .` logged `WARN: vendor 2796748885 unavailable, skipping: get vendor sales: bungie api error 1622 (HTTP 500): DestinyInvalidRequest` for both configured vendor hashes, then exited normally with no shader checks.

**Root cause — the configured vendor hashes were stale/wrong, and several code assumptions no longer matched the live manifest:**

1. **`2796748885` is not a vendor at all.** The repo's `AdaVendorHash` constant (and `config.toml`) referenced a hash that does not exist in the current manifest. The real Ada-1 (Armor Synthesis / shaders) is **`350061650`**. The singular vendor endpoint returns `1622 DestinyInvalidRequest` (HTTP 500) whenever the requested hash is not in the character's current vendor set — that is the source of the 500.
2. **`788270413` (Tess Everis) is valid but disabled** (`enabled: false` in the manifest) and absent from the character's vendor rotation. The working Eververse storefront is **`3361454721`** (same display name, `enabled: true`, present in the character's vendor list).
3. **`ShaderCategoryHash` was wrong for this manifest.** The old constant `255991429` no longer exists. Shaders now carry item category **`41`** (traitId `item.shader`; verified for Molten Copper, Arctic Pearl, etc.). With the old constant, `IsShader` returned false for everything and no shader was ever detected.
4. **`GetVendorSales` parsed the wrong response shape.** The singular endpoint returns `Response.sales.data.<vendorItemIndex>` — the sales component is *nested* under `sales`, not at the top level of `Response`. The prior fix (Fix 4) assumed a flat top-level `data`, so `sales` always came back empty (0 entries) even for successful calls.
5. **Vendor display name lives at `displayProperties.name`**, not a top-level `displayName` field, so `GetVendorName` always fell back to `"Vendor {hash}"`.
6. **Owned-shader detection only scanned inventory.** Shaders are *collectibles* — players own them via the account-wide Collections, not by carrying them. The app reported only 2 owned shaders (inventory) and false-positives for shaders the player had already collected.

**Fixes (all verified against the live API):**

| File | Change |
|---|---|
| `config.toml` | `hashes = [350061650, 3361454721]` — Ada-1 + Eververse (Tess), both valid + currently available |
| `internal/bungie/types.go` | `ShaderCategoryHash = 41` (was 255991429); `AdaVendorHash = 350061650` (was 2796748885); added `ComponentCollectibles = 800` |
| `internal/bungie/vendor.go` | Added `DestinyVendorSalesResponse` wrapper (`sales` nested); `GetVendorSales` reads `salesResp.Sales.Data`; `DestinyVendorDefinition` now reads `displayProperties.name` |
| `internal/bungie/manifest.go` | Added `CollectibleHash` to `DestinyInventoryItemDefinition`; added `IsCollected(itemHash, collected)`; updated stale comments |
| `internal/bungie/profile.go` | `ProfileResponse` + structs for the Collectibles component (800); `GetProfile` requests `components=100,102,200,201,800`; `ProfileData.CollectedCollectibles`; owned collectible = state bit 0 (NotYetCollected) clear |
| `internal/scout/scout.go` | `CheckVendor` takes the collected set and treats a sale as owned if `IsCollected` (manifest collectibleHash in collected set) or in inventory |
| `internal/config/config.go`, `config_test.go` | Template/test vendor hash updated to 350061650 |

**Verified end-to-end:** `go run .` now completes with no 500, no WARNs, and reports `No new shaders found.` when the player owns every shader the configured vendors currently sell (Ada-1 currently sells 6 shaders; the player's account has all 6 collected). Tess currently sells 0 shaders (223 non-shader items; the only shader-named item is actually a weapon ornament).

## Addendum 2 (2026-08-14) — Eververse Bright Dust rotator

**Symptom:** The user reported Tess selling Pixel Imperfect, Warrior's Iron, Celestia, and Crimson Passion for 300 Bright Dust, but the app found 0 shaders at the configured Eververse hash (3361454721).

**Root cause:** The Eververse bright-dust shader rotation is a **separate vendor** from the silver storefront: vendor **2041776156** (`vendorIdentifier = EVERVERSE_BRIGHT_DUST_ROTATOR_LEGENDARY_SHADERS`), which sells only shaders for Bright Dust (2817410917). It was not in the configured vendor list. It also has an empty `displayProperties.name`, so `GetVendorName` needed a `vendorIdentifier` fallback.

**Additional stale constant found:** `BrightDustItemHash` was `2415876716` (does not exist in the manifest). The live Bright Dust hash is **2817410917**; Silver is **3147280338**. The cost formatter now names both currencies.

**Fixes:**
- `config.toml` — added `2041776156` to `hashes`.
- `internal/bungie/vendor.go` — `DestinyVendorDefinition` now reads `vendorIdentifier`; `GetVendorName` maps `EVERVERSE_BRIGHT_DUST_ROTATOR_LEGENDARY_SHADERS` → "Eververse Bright Dust Shaders".
- `internal/discord/message.go` — `BrightDustItemHash = 2817410917`; added `SilverItemHash = 3147280338` and silver formatting.
- `main.go` — alert details are logged before sending; a Discord delivery failure is no longer fatal (exit 0) since the check itself succeeded.

**Verified end-to-end:** The app now reports exactly one alert — **Celestia** (912276057, 300 Bright Dust) at Eververse Bright Dust Shaders — matching the player's collectible state (Celestia's collectible is absent; the other three are collected). The Discord send still fails with HTTP 401 because `discord.token` in `config.toml` is not a valid bot token (separate config issue — the user must supply a valid token).

## Addendum 3 (2026-08-14) — Collectibles split across profile & character levels

**Symptom:** After Addendum 2, the app alerted for Celestia even though the player already owned it.

**Root cause (shader-scout bug, not the API):** Bungie splits the Collectibles component (800) across two levels. The player's Celestia collectible (1915346023) lives only in **characterCollectibles** (state=64 on all 3 characters) while Pixel Imperfect / Warrior's Iron / Crimson Passion live only in **profileCollectibles**. The code read only `profileCollectibles`, so any shader whose collectible data is character-level was treated as unowned.

**Fix (`internal/bungie/profile.go`):**
- Added `CharacterCollectibles` (`DictionaryComponentResponseOfDestinyCollectiblesComponent`) to `ProfileResponse`.
- `GetProfile` now merges collectible state from **both** `profileCollectibles` and `characterCollectibles`; a collectible with the NotYetCollected bit (0x1) clear at either level counts as owned.

**Verified:** `go run .` reports `No new shaders found.` — Celestia is no longer falsely alerted. The fix is rotation-proof: the next Eververse bright-dust set of four will be checked against the merged collectible set regardless of which level the API reports them at.
