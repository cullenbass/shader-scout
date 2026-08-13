# Shader Scout — Remediation Plan

**Source:** Findings from `FINDINGS.md` (Bungie OpenAPI spec validation, 2025-08-01) plus code review of `internal/bungie/` and `internal/scout/`.
**Goal:** Make every Bungie API call correct against the spec so the scout cycle produces real, accurate alerts.

---

## Issue Inventory

| # | Issue | Location | Severity | Source |
|---|---|---|---|---|
| 1 | Success check uses `ErrorCode != 0`, but Bungie returns `ErrorCode = 1` (CommonSuccess) on every successful response — **all API calls report errors** | `client.go:123`, `profile.go:77` | **Critical** | Code review (spec envelope example in FINDINGS.md shows `"ErrorCode": 1`) |
| 2 | Vendor request sends components `200,201` (Characters/CharacterInventories) instead of `400,402` (Vendors/VendorSales) | `vendor.go:29`, `types.go:49-50` | **High** | FINDINGS.md |
| 3 | Vendor response parsed as flat `{"Sales": {...}}`; spec returns `{"sales": {"data": {<vendorItemIndex>: ...}, "privacy": ..., "disabled": ...}}` — unmarshal always fails | `vendor.go:21-23` | **High** | FINDINGS.md |
| 4 | Profile request sends components `100,101,102,105`; spec: Profiles=100, ProfileInventories=102, Characters=200, CharacterInventories=201 — character inventories silently missing | `profile.go:69-72`, `types.go:44-47` | **High** | FINDINGS.md |
| 5 | SearchPlayer posts form-urlencoded `formData=membershipType:0&membershipName:<name>#1234`; spec requires JSON `{"displayName": ..., "displayNameCode": ...}` | `profile.go:46-56` | **High** | FINDINGS.md |
| 6 | `MembershipTypeAll = 0`; spec: `All = -1` (`0` = None) — searches no platform | `types.go:32`, `profile.go:51/54` | **High** | FINDINGS.md |
| 7 | SearchPlayer path missing trailing slash (low — Bungie tolerates it) | `profile.go:51` | Low | FINDINGS.md |
| 8 | Wrong membership constants: `BungieNet=1` should be 254 (BungieNext), `Xbox=3` should be 1 (TigerXbox) | `types.go:33,35` | Medium | FINDINGS.md |
| 9 | Shader filtering is non-functional: `RunCheck` calls `ExtractOwnedShaders(profileData, nil)` — owned set is always empty, and `ExtractShaderSales` doesn't filter by shader category — **every vendor sale becomes an alert** | `scout.go:53`, `profile.go:159`, `vendor.go:48` | **High** (functional) | Code review |
| 10 | No `internal/bungie/manifest.go` exists despite PLAN.md layout — required for shader-category filtering (owned items and sale items carry only `itemHash`, not `itemCategoryHashes`) | missing file | High (functional) | Code review |
| 11 | All go.mod deps marked `// indirect`; `go mod tidy` needed | `go.mod` | Low | Code review |

---

## Fixes (in priority order)

### Fix 1 — Bungie success check (Critical)

Bungie's envelope returns `"ErrorCode": 1, "ErrorStatus": "Success"` for successful calls. Both success checks must treat `1` as success:

- `internal/bungie/client.go:123` (`execute`): change `if bungieResp.ErrorCode != 0` → `if bungieResp.ErrorCode != 1`. Also drop the redundant `(errorCode=%d)` duplication in the message (prints the same value twice).
- `internal/bungie/profile.go:77` (`SearchPlayer`): same change.
- Update the doc comment at `client.go:80` ("non-zero ErrorCode" → "any ErrorCode other than 1 (CommonSuccess)").

> Verify against the spec enum `PlatformErrorCodes.CommonSuccess` before merging. If any endpoint is found to return a different success code, centralize the check as `isSuccess(errCode int) bool`.

### Fix 2 — Vendor sales: components + response shape (High)

`internal/bungie/types.go`:
- `ComponentVendors` → `400`, `ComponentVendorSales` → `402` (currently 200/201).
- Replace `DestinyVendorSalesComponent`:
  ```go
  type DestinyVendorSalesComponent struct {
      Data     map[int32]*DestinyVendorSaleEntry `json:"data"`
      Privacy  int                               `json:"privacy"`
      Disabled bool                              `json:"disabled"`
  }
  ```

`internal/bungie/vendor.go`:
- Request `?components=400,402`.
- Read from `(*salesResp).Data` instead of `.Sales`.
- The map key is `vendorItemIndex` (int32) — a vendor-relative index, **not** an item hash. Keep it as the key only if the scout needs it; otherwise iterate values. Change `VendorData.Sales` map key type to `int32` to match semantics (or drop the map entirely and use a slice — nothing downstream uses the key).
- Fix `GetVendorSales` signature: `characterID string` → `characterID int64` (caller already formats it; change call site in `scout.go:66`).
- Update doc comments (currently claim components 200,201).

### Fix 3 — Profile components (High)

`internal/bungie/types.go`:
- `ComponentProfileInventories` → `102` (was 101), add `ComponentCharacters = 200` (was `ComponentCharacterProfiles = 102`), `ComponentCharacterInventories = 201` (was 105).
- Update struct doc comments: `DestinyCharacterComponent` is component **200**, `DestinyInventoryComponent` covers **102** (profile) / **201** (character).

`internal/bungie/profile.go`:
- `GetProfile` requests `components=100,102,200,201` (Profiles, ProfileInventories, Characters, CharacterInventories).
- No struct changes needed — response structs already match the spec; only the requested IDs were wrong.

### Fix 4 — SearchPlayer: JSON body, All=-1, trailing slash (High)

`internal/bungie/profile.go`:
- Build JSON body: `{"displayName": "<name>", "displayNameCode": <tag>}` with `Content-Type: application/json`.
- Use `membershipType = -1` (All) in the URL path.
- Add trailing slash: `/Destiny2/SearchDestinyPlayerByBungieName/-1/`.
- Keep `X-API-Key` header; no OAuth token on this endpoint (spec: API key only).

`internal/bungie/types.go`:
- `MembershipTypeAll = -1`.
- `MembershipTypeBungieNet = 254` (BungieNext), `MembershipTypeXbox = 1` (TigerXbox). `MembershipTypePSN = 2` already correct.
- If the fix uses a hardcoded `-1`, reference `MembershipTypeAll` instead.

### Fix 5 — Shader filtering + manifest support (High, functional)

The pipeline currently alerts on **everything** the vendor sells. Shaders must be identified by `itemCategoryHashes` containing `255991429`, which requires `DestinyInventoryItemDefinition` lookups from the manifest for both owned items and sale items.

Options (pick one):
- **A (preferred, per PLAN.md):** Add `internal/bungie/manifest.go` — `GET /Destiny2/Manifest/`, download the SQLite content DB, and look up item definitions by hash. Cache the DB path in config.
- **B (quick fallback):** Seed a hardcoded set of known shader item hashes (community-maintained list) and pass it to `ExtractOwnedShaders`/`ExtractShaderSales`.

Then wire it up:
- `scout.go:53` — stop passing `nil`; pass the resolved shader hash set.
- `ExtractShaderSales` — filter sale entries to shader category and populate `Name` from the item definition (currently `"Shader %d"` placeholder).
- Remove the TODO at `scout.go:51-53` and the stale note at `profile.go:158-159`.

### Fix 6 — Housekeeping (Low)

- `go mod tidy` — discordgo, go-toml, etc. are used directly and shouldn't be marked `// indirect`.
- `go vet ./...` and `gofmt` after edits.

---

## Verification

1. `go build ./...` and `go vet ./...` — no errors.
2. `go test ./...` — existing config tests still pass; add unit tests:
   - `DestinyVendorSalesComponent` unmarshal against a fixture with the real `{"data": {...}, "privacy": 1, "disabled": false}` shape.
   - `SearchPlayer` request construction: JSON content-type, body, path `/.../-1/`.
   - `execute` success path with `ErrorCode: 1` (no error) and `ErrorCode: 5` (error).
3. **Live smoke test** (requires API key + OAuth): run `main.go --auth-only`, then a check cycle with `--vendors.hashes` limited to Ada. Confirm:
   - SearchPlayer returns the correct membership (previously searched `None`).
   - `GetProfile` returns non-empty `CharacterItems` (previously silently empty).
   - `GetVendorSales` no longer errors on unmarshal.
   - Alert count matches only unowned shaders (not all vendor items).
4. Re-run the FINDINGS.md validation checklist against the fixed code to confirm each ❌ becomes ✅.

---

## Out of Scope / Follow-ups

- Deduplication of repeated shader alerts (noted as "skip for now" in PLAN.md).
- Multiple-vendor configuration beyond Ada — already structured via `cfg.Vendors.Hashes`.
- Rate-limit retry hardening in `execute` (single retry is fine for a daily cron; revisit if throttling observed).
