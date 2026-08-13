# Findings: Bungie API Endpoint Validation

**Date:** 2025-08-01
**Spec validated against:** `bungie-openapi-2.json` (v2.21.9, OpenAPI 3.0.0, downloaded from `Bungie-net/api` master on GitHub)

> **Note:** The previous local `bungie-openapi-2.json` was a Swagger 2.0 file that was missing the search endpoint's `requestBody` definition entirely. It has been replaced with the GitHub copy (same API version, complete documentation) per the validation instruction.

**Build status:** `go build ./...` succeeds — all findings below are runtime/data mismatches, not compile errors.

---

## Endpoint 1: `POST /Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/` — ❌ FAIL

**File:** `internal/bungie/profile.go` — `SearchPlayer()`
**Spec operation:** `Destiny2.SearchDestinyPlayerByBungieName`

| # | Aspect | Spec documents | Code does | Severity |
|---|---|---|---|---|
| 1 | Request body | **Required** `application/json` body, schema `User.ExactSearchRequest`: `{"displayName": "<name>", "displayNameCode": 1234}` | `application/x-www-form-urlencoded` body: `formData=membershipType:0&membershipName:<name>#1234` (profile.go:50-56) | **High** — wrong Content-Type and payload structure |
| 2 | `membershipType` value | `All` = **-1** (`BungieMembershipType` enum); `0` = `None` | `MembershipTypeAll = 0` used in both the URL path and body (types.go:32, profile.go:51/54) | **High** — searches `None` instead of all platforms |
| 3 | Path | `/Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/` (trailing slash) | `/Destiny2/SearchDestinyPlayerByBungieName/0` — missing trailing slash | Low — Bungie generally tolerates this |

**OK:**
- HTTP method POST ✓
- `X-API-Key` header ✓ (spec requires API key on every request)
- Response parsing ✓ — `PlayerSearchResponse` matches all 10 fields of `User.UserInfoCard`

**Supporting evidence:** Bungie's own help page for this endpoint shows the request body example as `{"displayName": null, "displayNameCode": 0}`, confirming the JSON `ExactSearchRequest` format.

---

## Endpoint 2: `GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/` — ❌ FAIL (components)

**File:** `internal/bungie/profile.go` — `GetProfile()`
**Spec operation:** `Destiny2.GetProfile`

| # | Aspect | Spec documents | Code does | Severity |
|---|---|---|---|---|
| 1 | `components` query | Valid values per `Destiny.DestinyComponentType` enum (see table below) | Requests `components=100,101,102,105` | **High** — wrong components requested |
| 2 | Component constant labels | Identifiers tied to specific numeric values | Constants are mislabeled (types.go:44-47) | Medium — misleading code |

**Component mismatch table** (types.go:44-47 vs. spec enum):

| Code constant | Value | Spec identifier at that value | Intended component | Correct value |
|---|---|---|---|---|
| `ComponentProfiles` | 100 | `Profiles` | Profiles | 100 ✓ |
| `ComponentProfileInventories` | 101 | **`VendorReceipts`** | ProfileInventories | **102** |
| `ComponentCharacterProfiles` | 102 | **`ProfileInventories`** | Characters | **200** |
| `ComponentCharacterInventories` | 105 | **`PlatformSilver`** | CharacterInventories | **201** |

**Net effect:** The request actually asks for Profiles, VendorReceipts, ProfileInventories, and PlatformSilver. Profile inventory (vault) data happens to arrive (102 = ProfileInventories), but `characters` (200) and `characterInventories` (201) are never requested — `GetProfile` silently returns an empty `CharacterItems` map. Character inventory data is missing without any error.

**OK:**
- URL path, param order, and trailing slash ✓
- Query param name `components` ✓
- Response structs ✓ — `ProfileResponse`, component wrappers (`SingleComponentResponseOf...`, `DictionaryComponentResponseOfint64And...`), `DestinyProfileComponent`, `DestinyInventoryComponent`, `DestinyCharacterComponent`, `DestinyItemComponent` all match the spec fields

---

## Endpoint 3: `GET /Destiny2/{membershipType}/Profile/{destinyMembershipId}/Character/{characterId}/Vendors/{vendorHash}/` — ❌ FAIL (always errors)

**File:** `internal/bungie/vendor.go` — `GetVendorSales()`
**Spec operation:** `Destiny2.GetVendor`

| # | Aspect | Spec documents | Code does | Severity |
|---|---|---|---|---|
| 1 | `components` query | Vendors = **400**, VendorSales = **402** | Requests `components=200,201` (types.go:49-50) — those are `Characters`/`CharacterInventories` | **High** — vendor components never requested |
| 2 | Response shape | `sales` = `DictionaryComponentResponseOfint32AndDestinyVendorSaleItemComponent`: `{"data": {<vendorItemIndex>: DestinyVendorSaleItemComponent}, "privacy": int, "disabled": bool}` | Expects flat map `{"Sales": {...}}` (vendor.go:21-23) | **High** — JSON unmarshal always errors |
| 3 | Map key semantics | Keyed by `vendorItemIndex` (int32) | Treated as a "sale hash" (vendor.go:21, 34) | Medium — wrong semantics even after fixing #2 |
| 4 | `characterId` type | int64 path param | `characterID string` in signature (vendor.go:30) | Low — works over HTTP, wrong signature |

**Why #2 always fails:** Go's `encoding/json` matches `Sales` to the JSON `sales` key case-insensitively, but the value is `{"data": {...}, "privacy": 1, "disabled": false}`. Unmarshaling `privacy: 1` (a number) into `map[string]*DestinyVendorSaleEntry` produces a hard error (`cannot unmarshal number into Go value of type ...DestinyVendorSaleEntry`), so `execute()`'s `json.Unmarshal` fails on every call.

**Correct shape (per spec):**
```json
"sales": {
  "data": {
    "0": { "itemHash": 12345, "costs": [{"itemHash": 678, "quantity": 10}], "saleStatus": 1, ... }
  },
  "privacy": 1,
  "disabled": false
}
```

**OK:**
- URL path, param order, and trailing slash ✓
- The fields the code wants (`itemHash`, `costs`) exist on `DestinyVendorSaleItemComponent` ✓ — but nested under `sales.data.<index>`
- `DestinyItemQuantity` fields (`itemHash`, `quantity`) match `DestinyCostEntry` ✓

---

## Endpoint 4: `POST /platform/app/oauth/token/` — ✅ PASS

**File:** `internal/bungie/oauth.go` — `exchangeCode()`, `refreshToken()`

- `OAuthTokenURL` (`https://www.bungie.net/Platform/App/OAuth/token/`) exactly matches the spec's `securitySchemes.oauth2.flows.authorizationCode.tokenUrl` and `refreshUrl` ✓
- Initial auth: `grant_type=authorization_code` + `code`, Basic auth (`client_id:client_secret`), form-urlencoded ✓
- Refresh: `grant_type=refresh_token` + `refresh_token`, Basic auth, form-urlencoded ✓
- Not an API path operation in the spec — documented only via the OAuth flow URLs; code matches those URLs exactly.

---

## Endpoint 5: `GET /en/OAuth/Authorize` — ✅ PASS

**File:** `internal/bungie/oauth.go` — `buildAuthorizeURL()`

- `OAuthAuthorizeURL` (`https://www.bungie.net/en/OAuth/Authorize`) exactly matches the spec's `authorizationUrl` ✓
- Query params (`client_id`, `response_type=code`, `state`, `redirect_uri`) match the OAuth authorization code flow ✓

---

## Non-Endpoint Constants — ❌ PARTIAL

**File:** `internal/bungie/types.go`

| Constant | Value | Spec says | Verdict |
|---|---|---|---|
| `OAuthScope` | `ReadDestinyInventoryAndVault` | Present in spec scopes | ✓ |
| `MembershipTypeAll` | 0 | `All` = **-1** (`0` = `None`) | ❌ wrong value (used by SearchPlayer) |
| `MembershipTypeBungieNet` | 1 | `BungieNext` = **254** (`1` = `TigerXbox`) | ❌ wrong value + label |
| `MembershipTypePSN` | 2 | `TigerPsn` = 2 | ✓ |
| `MembershipTypeXbox` | 3 | `TigerXbox` = **1** (`3` = `TigerSteam`) | ❌ wrong value |
| `ShaderCategoryHash` | 255991429 | Manifest hash, not an API enum | N/A |
| `AdaVendorHash` | 2796748885 | Manifest hash, not an API enum | N/A |
| `BungieResponse` envelope | — | Matches spec response schema (`Response`, `ErrorCode`, `ThrottleSeconds`, `ErrorStatus`, `Message`, `MessageData`, `DetailedErrorTrace`) | ✓ |

---

## Summary

| Endpoint | Status |
|---|---|
| 1. SearchDestinyPlayerByBungieName | ❌ body format, membershipType value, trailing slash |
| 2. GetProfile | ❌ wrong component IDs (character inventories silently missing) |
| 3. GetVendorSales | ❌ wrong component IDs + wrong response shape (always errors) |
| 4. OAuth token | ✅ |
| 5. OAuth authorize | ✅ |

## Priority Fixes (in order)

1. **vendor.go / types.go** — Request `components=400,402`; parse `sales.data.<index>` with a `data`/`privacy`/`disabled` wrapper struct; key by `vendorItemIndex`.
2. **profile.go / types.go** — Request `components=100,102,200,201`; fix constant labels (ProfileInventories=102, Characters=200, CharacterInventories=201).
3. **profile.go / types.go** — SearchPlayer: POST JSON `{"displayName": "<name>", "displayNameCode": <tag>}` with `Content-Type: application/json`; use `membershipType=-1` (All); add trailing slash to the URL.
4. **types.go** — Correct membership type constants (`All=-1`, `BungieNet=254`, `Xbox=1`).
