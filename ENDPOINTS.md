# Bungie API Endpoints

## Base URL

All API endpoints are relative to: `https://www.bungie.net/Platform`

---

## 1. `POST /Destiny2/SearchDestinyPlayerByBungieName/{membershipType}/`

- **File**: `internal/bungie/profile.go`
- **Function**: `SearchPlayer()`
- **Auth**: API key only (`X-API-Key` header)
- **Method**: POST with `application/x-www-form-urlencoded` body
- **Body**: `formData=membershipType:{membershipType}&membershipName:{name}#{tag}`
- **Purpose**: Looks up a Destiny 2 player by their global name (e.g., "Player#1234") and returns their membership ID, platform membership type, display name, and last-played date.

---

## 2. `GET /Destiny2/{membershipType}/Profile/{membershipId}/`

- **File**: `internal/bungie/profile.go`
- **Function**: `GetProfile()`
- **Auth**: OAuth bearer token + API key
- **Method**: GET
- **Query Params**: `components=100,101,102,105` (Profiles, ProfileInventories, CharacterProfiles, CharacterInventories)
- **Purpose**: Fetches the user's Destiny 2 profile instance, character IDs, and inventory data. Used to extract owned shaders from both profile-level (vault) and character-level inventories by filtering items with `ShaderCategoryHash` (255991429) in their `itemCategoryHashes`.

---

## 3. `GET /Destiny2/{membershipType}/Profile/{membershipId}/Character/{characterId}/Vendors/{vendorHash}/`

- **File**: `internal/bungie/vendor.go`
- **Function**: `GetVendorSales()`
- **Auth**: OAuth bearer token + API key
- **Method**: GET
- **Query Params**: `components=200,201` (Vendors, VendorSales)
- **Purpose**: Fetches the current vendor sales for a specific vendor (e.g., Ada, vendor hash 2796748885) and character. Used to extract which shaders are currently available for purchase.

---

## 4. `POST /platform/app/oauth/token/`

- **File**: `internal/bungie/oauth.go`
- **Functions**: `exchangeCode()`, `refreshToken()`
- **Auth**: HTTP Basic auth (`client_id:client_secret`)
- **Method**: POST with `application/x-www-form-urlencoded` body
- **Body (initial auth)**: `grant_type=authorization_code&code={code}`
- **Body (refresh)**: `grant_type=refresh_token&refresh_token={refresh_token}`
- **Purpose**: Exchanges an OAuth authorization code for access/refresh tokens (initial login), or refreshes an expired access token using the stored refresh token. Called by `Authorize()` for initial auth and `EnsureValidToken()` for refreshes.

---

## 5. `GET /en/OAuth/Authorize`

- **File**: `internal/bungie/oauth.go`
- **Function**: `buildAuthorizeURL()` (called by `Authorize()`)
- **Auth**: None (opens in user's browser)
- **Method**: GET
- **Query Params**: `client_id={client_id}&response_type=code&state={state}`
- **Purpose**: Constructs the URL that the user's browser navigates to for the OAuth 2.0 authorization consent screen. The browser is opened via `openBrowser()` and the user is redirected back to a local callback server upon approval.

---

## Non-Endpoint Constants

The following are referenced in the code but are not HTTP endpoints:

| Constant | Value | Purpose |
|---|---|---|
| `ShaderCategoryHash` | `255991429` | Filters inventory items to shaders |
| `AdaVendorHash` | `2796748885` | Ada's vendor ID for vendor sales lookups |
| `MembershipTypeAll` | `0` | Used in player search |
| `OAuthScope` | `ReadDestinyInventoryAndVault` | Scope requested during OAuth |
