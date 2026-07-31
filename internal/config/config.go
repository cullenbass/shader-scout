package config

import (
	"errors"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// ErrConfigNotFound is returned when the config file does not exist.
var ErrConfigNotFound = errors.New("config file not found")

// Load reads a TOML config file at the given path and returns a populated Config.
// If the file does not exist, it returns ErrConfigNotFound.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrConfigNotFound
			}
		return nil, err
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Save writes the Config struct back to a TOML file at the given path.
// The file is written with mode 0600 since the config contains secrets.
func Save(path string, cfg *Config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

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
