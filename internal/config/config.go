package config

// Config holds the full TOML configuration for the application.
type Config struct {
	Bungie   BungieConfig   `toml:"bungie"`
	Discord  DiscordConfig  `toml:"discord"`
	Destiny  DestinyConfig  `toml:"destiny"`
	Vendors  VendorsConfig  `toml:"vendors"`
}

// BungieConfig holds credentials for the Bungie API.
type BungieConfig struct {
	APIKey             string `toml:"api_key"`
	ClientID           uint   `toml:"client_id"`
	ClientSecret       string `toml:"client_secret"`
	OAuthAccessToken   string `toml:"oauth_access_token"`
	OAuthRefreshToken  string `toml:"oauth_refresh_token"`
	OAuthTokenExpiresAt int64 `toml:"oauth_token_expires_at"`
	MembershipID       uint64 `toml:"membership_id"`
}

// DiscordConfig holds credentials for the Discord bot.
type DiscordConfig struct {
	Token     string `toml:"token"`
	ChannelID string `toml:"channel_id"`
}

// DestinyConfig holds user display preferences.
type DestinyConfig struct {
	GlobalName string `toml:"global_name"`
}

// VendorsConfig holds the list of vendor hashes to monitor.
type VendorsConfig struct {
	Hashes []uint `toml:"hashes"`
}
