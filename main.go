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

func main() {
	configPath := flag.String("config", "./config.toml", "path to config file")
	authOnly := flag.Bool("auth-only", false, "perform OAuth authorization then exit")
	testMessage := flag.Bool("test-message", false, "send a test message via Discord and exit (does not touch the Bungie API)")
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

	// Create Discord notifier.
	notifier, err := discord.NewNotifier(cfg.Discord.Token, cfg.Discord.UserID)
	if err != nil {
		log.Printf("ERROR: failed to create Discord notifier: %v", err)
		os.Exit(4)
	}
	defer notifier.Close()

	// Create Scout with manifest cache and run check.
	manifestCache := bungie.NewManifestCache(client)
	sc := scout.NewScout(client, manifestCache)
	alerts, err := scout.RunCheck(sc, cfg)
	if err != nil {
		log.Printf("ERROR: scout check failed: %v", err)
		os.Exit(3)
	}

	// If alerts found, send Discord notification.
	if len(alerts) > 0 {
		log.Printf("INFO: Found %d shader alert(s):", len(alerts))
		for _, alert := range alerts {
			log.Printf("  - %s at %s", alert.Name, alert.VendorName)
		}
		log.Println("INFO: Sending Discord notification...")
		if err := notifier.Send(alerts); err != nil {
			// Notification delivery failure is not fatal: the scout check itself
			// succeeded. Log the error so the user knows delivery failed, but
			// still exit cleanly.
			log.Printf("ERROR: failed to send Discord notification: %v", err)
			os.Exit(0)
		}
		log.Println("INFO: Notification sent successfully.")
	} else {
		log.Println("INFO: No new shaders found.")
	}
}
