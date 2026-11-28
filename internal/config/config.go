package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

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

// WriteTemplate generates a human-readable TOML config file with placeholder
// values and inline comments, then writes it to the given path.
func WriteTemplate(path string) error {
	cfg := &Config{
		Bungie: BungieConfig{
			APIKey:       "your-bungie-api-key",
			ClientID:     12345,
			ClientSecret: "your-client-secret",
			CallbackPort: DefaultCallbackPort,
			CallbackCert: DefaultCallbackCert,
			CallbackKey:  DefaultCallbackKey,
		},
		Discord: DiscordConfig{
			Token:  "your-discord-bot-token",
			UserID: "123456789012345678",
		},
		Destiny: DestinyConfig{
			GlobalName: "Player#1234",
		},
		Vendors: VendorsConfig{
			Hashes: []uint{350061650, 2041776156},
		},
		Shaders: ShadersConfig{
			Ignore: []IgnoredShader{},
		},
	}
	return Save(path, cfg)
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
	Bungie  BungieConfig  `toml:"bungie"`
	Discord DiscordConfig `toml:"discord"`
	Destiny DestinyConfig `toml:"destiny"`
	Vendors VendorsConfig `toml:"vendors"`
	Shaders ShadersConfig `toml:"shaders"`
}

// DefaultCallbackPort is the default port for the OAuth callback server.
const DefaultCallbackPort = 54321

// DefaultCallbackCert is the default path for the callback server TLS cert.
const DefaultCallbackCert = "callback-server.pem"

// DefaultCallbackKey is the default path for the callback server TLS key.
const DefaultCallbackKey = "callback-server-key.pem"

// BungieConfig holds credentials for the Bungie API.
type BungieConfig struct {
	APIKey              string `toml:"api_key"`
	ClientID            uint   `toml:"client_id"`
	ClientSecret        string `toml:"client_secret"`
	OAuthAccessToken    string `toml:"oauth_access_token"`
	OAuthRefreshToken   string `toml:"oauth_refresh_token"`
	OAuthTokenExpiresAt int64  `toml:"oauth_token_expires_at"`
	MembershipID        uint64 `toml:"membership_id"`
	CallbackPort        int    `toml:"callback_port"`
	CallbackCert        string `toml:"callback_cert"`
	CallbackKey         string `toml:"callback_key"`
}

// DiscordConfig holds credentials for the Discord bot.
type DiscordConfig struct {
	Token  string `toml:"token"`
	UserID string `toml:"user_id"`
}

// DestinyConfig holds user display preferences.
type DestinyConfig struct {
	GlobalName string `toml:"global_name"`
}

// VendorsConfig holds the list of vendor hashes to monitor.
type VendorsConfig struct {
	Hashes []uint `toml:"hashes"`
}

// ShadersConfig holds shader alert preferences.
type ShadersConfig struct {
	// Ignore lists shaders the user has muted: they are still logged as seen,
	// but never included in a Discord notification. Populate it with the
	// --ignore flag, or edit it by hand to un-mute a shader (delete its entry).
	Ignore []IgnoredShader `toml:"ignore"`
}

// IgnoredShader is one entry of the ignore list. ItemHash is the identity used
// for matching; Name is stored purely so the config stays readable by humans.
type IgnoredShader struct {
	ItemHash uint32 `toml:"item_hash"`
	Name     string `toml:"name"`
}

// IgnoredHashSet returns the set of item hashes the user has muted. Entries
// without a hash (hand-written placeholders) are skipped.
func (c *Config) IgnoredHashSet() map[uint32]bool {
	set := make(map[uint32]bool, len(c.Shaders.Ignore))
	for _, entry := range c.Shaders.Ignore {
		if entry.ItemHash == 0 {
			continue
		}
		set[entry.ItemHash] = true
	}
	return set
}

// AddIgnored appends the given entries to the ignore list, skipping any whose
// item hash is already present or is zero, and keeps the list sorted by name so
// config diffs stay stable. It returns only the entries that were newly added.
// The caller is responsible for persisting the config with Save.
func (c *Config) AddIgnored(entries []IgnoredShader) []IgnoredShader {
	existing := c.IgnoredHashSet()
	var added []IgnoredShader

	for _, entry := range entries {
		if entry.ItemHash == 0 || existing[entry.ItemHash] {
			continue
		}
		existing[entry.ItemHash] = true
		added = append(added, entry)
	}

	if len(added) == 0 {
		return nil
	}

	c.Shaders.Ignore = append(c.Shaders.Ignore, added...)
	slices.SortFunc(c.Shaders.Ignore, func(a, b IgnoredShader) int {
		if byName := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); byName != 0 {
			return byName
		}
		return cmp.Compare(a.ItemHash, b.ItemHash)
	})

	return added
}

// EffectiveCallbackPort returns the configured callback port, defaulting to DefaultCallbackPort.
func (c *BungieConfig) EffectiveCallbackPort() int {
	if c.CallbackPort == 0 {
		return DefaultCallbackPort
	}
	return c.CallbackPort
}

// EffectiveCallbackCert returns the configured cert path, defaulting to DefaultCallbackCert.
func (c *BungieConfig) EffectiveCallbackCert() string {
	if c.CallbackCert == "" {
		return DefaultCallbackCert
	}
	return c.CallbackCert
}

// EffectiveCallbackKey returns the configured key path, defaulting to DefaultCallbackKey.
func (c *BungieConfig) EffectiveCallbackKey() string {
	if c.CallbackKey == "" {
		return DefaultCallbackKey
	}
	return c.CallbackKey
}

// Validate checks that all required configuration fields are present.
// Returns a single error listing ALL missing fields, not just the first one.
func (c *Config) Validate() error {
	var missing []string

	if c.Bungie.APIKey == "" {
		missing = append(missing, "bungie.api_key")
	}
	if c.Bungie.ClientID == 0 {
		missing = append(missing, "bungie.client_id")
	}
	if c.Bungie.ClientSecret == "" {
		missing = append(missing, "bungie.client_secret")
	}
	if c.Discord.Token == "" {
		missing = append(missing, "discord.token")
	}
	if c.Discord.UserID == "" {
		missing = append(missing, "discord.user_id")
	}
	if c.Destiny.GlobalName == "" {
		missing = append(missing, "destiny.global_name")
	}
	if len(c.Vendors.Hashes) == 0 {
		missing = append(missing, "vendors.hashes")
	}

	if len(missing) == 0 {
		return nil
	}

	return fmt.Errorf("missing required config fields: %s", strings.Join(missing, ", "))
}
