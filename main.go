package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/cullenbass/shader-scout/internal/bungie"
	"github.com/cullenbass/shader-scout/internal/config"
	"github.com/cullenbass/shader-scout/internal/discord"
	"github.com/cullenbass/shader-scout/internal/scout"
)

// applyIgnoreMode implements --ignore: every unowned shader found by the scout
// check is recorded in the config ignore list and the file is persisted, so
// future runs log these shaders as seen instead of notifying for them. Only
// shaders the scout check reported as unowned can reach the list — shaders the
// tool already marks as owned or collected never become alerts, so there is
// nothing to mute for them. Re-running is idempotent: already-muted shaders are
// not re-added and a config with nothing new to mute is left untouched. It
// returns an error only when the config could not be written.
func applyIgnoreMode(configPath string, cfg *config.Config, alerts []scout.ShaderAlert) error {
	entries := scout.IgnoreEntries(alerts)
	added := cfg.AddIgnored(entries)

	if len(added) == 0 {
		log.Printf("INFO: Found %d unowned shader(s); all %d already on the ignore list.", len(alerts), len(entries))
		log.Printf("INFO: Nothing new to ignore; %s left unchanged.", configPath)
		return nil
	}

	if err := config.Save(configPath, cfg); err != nil {
		return fmt.Errorf("failed to save ignore list to %s: %w", configPath, err)
	}

	log.Printf("INFO: Found %d unowned shader(s) — collected shaders are never added; %d already on the ignore list.", len(alerts), len(entries)-len(added))
	log.Printf("INFO: Ignoring %d new shader(s) — written to %s:", len(added), configPath)
	for _, entry := range added {
		log.Printf("  - %s", entry.Name)
	}
	log.Printf("INFO: Ignore list now holds %d shader(s). No Discord notification sent.", len(cfg.Shaders.Ignore))
	return nil
}

func main() {
	configPath := flag.String("config", "./config.toml", "path to config file")
	authOnly := flag.Bool("auth-only", false, "perform OAuth authorization then exit")
	testMessage := flag.Bool("test-message", false, "send a test message via Discord and exit (does not touch the Bungie API)")
	ignoreMode := flag.Bool("ignore", false, "add every shader reported as unowned (not collected) to the config ignore list, log them, and exit without sending any Discord message")
	flag.Parse()

	// Load config.
	cfg, err := config.Load(*configPath)
	if err != nil {
		if err == config.ErrConfigNotFound {
			if err := config.WriteTemplate(*configPath); err != nil {
				log.Printf("ERROR: failed to write config template: %v", err)
				os.Exit(1)
			}
			fmt.Printf("Config template written to %s\n", *configPath)
			fmt.Println("Please fill in your credentials and run again.")
			os.Exit(1)
		}
		log.Printf("ERROR: failed to load config: %v", err)
		os.Exit(1)
	}

	// Validate config.
	if err := cfg.Validate(); err != nil {
		log.Printf("ERROR: config validation failed: %v", err)
		os.Exit(1)
	}

	log.Printf("INFO: Shader Scout starting up (config=%s)", *configPath)

	if *ignoreMode {
		log.Println("INFO: --ignore mode: unowned shaders will be added to the config ignore list; no Discord message will be sent.")
	}

	// Test-message mode: verify the Discord setup (bot token + user ID) without
	// contacting Bungie at all. This is useful for debugging notification
	// delivery (e.g. a 401 Unauthorized from an invalid bot token).
	if *testMessage {
		notifier, err := discord.NewNotifier(cfg.Discord.Token, cfg.Discord.UserID)
		if err != nil {
			log.Printf("ERROR: failed to create Discord notifier: %v", err)
			os.Exit(4)
		}
		defer notifier.Close()

		log.Println("INFO: Sending Discord test message...")
		if err := notifier.SendTestMessage(); err != nil {
			log.Printf("ERROR: failed to send Discord test message: %v", err)
			os.Exit(4)
		}
		log.Println("INFO: Discord test message sent successfully.")
		os.Exit(0)
	}

	// OAuth flow: auto-auth when tokens are missing or expired.
	client := bungie.NewClient(cfg.Bungie.APIKey, nil)
	client.SetOAuthCredentials(cfg.Bungie.ClientID, cfg.Bungie.ClientSecret)

	if cfg.Bungie.OAuthAccessToken == "" {
		log.Println("INFO: No OAuth tokens found, starting authorization flow...")
		tokenResp, err := bungie.Authorize(client, cfg.Bungie.EffectiveCallbackPort(), cfg.Bungie.EffectiveCallbackCert(), cfg.Bungie.EffectiveCallbackKey())
		if err != nil {
			log.Printf("ERROR: OAuth authorization failed: %v", err)
			os.Exit(2)
		}

		if err := config.SaveOAuthTokens(*configPath, cfg, tokenResp); err != nil {
			log.Printf("ERROR: failed to save OAuth tokens: %v", err)
			os.Exit(2)
		}
		log.Println("INFO: OAuth tokens saved successfully.")

		if *authOnly {
			log.Println("INFO: --auth-only flag set, exiting.")
			os.Exit(0)
		}
	} else {
		// Tokens exist — check expiry and refresh if needed.
		client.SetOAuthTokens(cfg.Bungie.OAuthAccessToken, cfg.Bungie.OAuthRefreshToken)
		newExpiry, err := bungie.EnsureValidToken(client, cfg.Bungie.OAuthTokenExpiresAt)
		if err != nil {
			log.Printf("ERROR: token refresh failed: %v", err)
			os.Exit(2)
		}
		// Save refreshed tokens and new expiry.
		cfg.Bungie.OAuthTokenExpiresAt = newExpiry
		cfg.Bungie.OAuthAccessToken = client.OAuthAccessToken()
		cfg.Bungie.OAuthRefreshToken = client.OAuthRefreshToken()
		if err := config.Save(*configPath, cfg); err != nil {
			log.Printf("ERROR: failed to save refreshed tokens: %v", err)
			os.Exit(2)
		}
	}

	// Create Scout with manifest cache and run check.
	manifestCache := bungie.NewManifestCache(client)
	sc := scout.NewScout(client, manifestCache)
	alerts, err := scout.RunCheck(sc, cfg)
	if err != nil {
		log.Printf("ERROR: scout check failed: %v", err)
		os.Exit(3)
	}

	// Ignore mode: mute every unowned shader that was just found by writing it
	// into the config ignore list. Discord is never contacted in this mode, so
	// the flag works even with a missing or invalid bot token.
	if *ignoreMode {
		if err := applyIgnoreMode(*configPath, cfg, alerts); err != nil {
			log.Printf("ERROR: %v", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Normal run: shaders on the ignore list are logged as seen but never sent.
	toNotify, skipped := scout.PartitionIgnored(alerts, cfg.IgnoredHashSet())
	scout.LogSkipped(skipped)

	// Create Discord notifier.
	notifier, err := discord.NewNotifier(cfg.Discord.Token, cfg.Discord.UserID)
	if err != nil {
		log.Printf("ERROR: failed to create Discord notifier: %v", err)
		os.Exit(4)
	}
	defer notifier.Close()

	// If alerts found, send Discord notification.
	if len(toNotify) > 0 {
		log.Printf("INFO: Found %d shader alert(s):", len(toNotify))
		for _, alert := range toNotify {
			log.Printf("  - %s at %s", alert.Name, alert.VendorName)
		}
		log.Println("INFO: Sending Discord notification...")
		if err := notifier.Send(toNotify); err != nil {
			// Notification delivery failure is not fatal: the scout check itself
			// succeeded. Log the error so the user knows delivery failed, but
			// still exit cleanly.
			log.Printf("ERROR: failed to send Discord notification: %v", err)
			os.Exit(0)
		}
		log.Println("INFO: Notification sent successfully.")
	} else if len(skipped) > 0 {
		log.Println("INFO: No new shaders to notify — everything found is on the ignore list.")
	} else {
		log.Println("INFO: No new shaders found.")
	}
}
