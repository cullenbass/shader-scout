package config

import (
	"os"
	"strings"
	"testing"
)

func TestWriteTemplate(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/config.toml"

	err := WriteTemplate(path)
	if err != nil {
		t.Fatalf("WriteTemplate failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read generated file: %v", err)
	}

	content := string(data)
	expectedFields := []string{
		"your-bungie-api-key",
		"your-client-secret",
		"your-discord-bot-token",
		"123456789012345678",
		"Player#1234",
		"350061650", // Ada-1 (shader vendor)
	}

	for _, field := range expectedFields {
		if !strings.Contains(content, field) {
			t.Errorf("template missing expected value %q\ngot:\n%s", field, content)
		}
	}

	// Verify it can be loaded back
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("failed to load generated template: %v", err)
	}

	if cfg.Bungie.APIKey != "your-bungie-api-key" {
		t.Errorf("expected bungie api_key placeholder, got %q", cfg.Bungie.APIKey)
	}
	if cfg.Destiny.GlobalName != "Player#1234" {
		t.Errorf("expected destiny global_name placeholder, got %q", cfg.Destiny.GlobalName)
	}
}

func TestValidate_AllFieldsPresent(t *testing.T) {
	cfg := &Config{
		Bungie: BungieConfig{
			APIKey:       "key",
			ClientID:     1,
			ClientSecret: "secret",
		},
		Discord: DiscordConfig{
			Token:  "token",
			UserID: "ch",
		},
		Destiny: DestinyConfig{
			GlobalName: "Player",
		},
		Vendors: VendorsConfig{
			Hashes: []uint{123},
		},
	}
	err := cfg.Validate()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestValidate_AllFieldsMissing(t *testing.T) {
	cfg := &Config{}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	expectedFields := []string{
		"bungie.api_key",
		"bungie.client_id",
		"bungie.client_secret",
		"discord.token",
		"discord.user_id",
		"destiny.global_name",
		"vendors.hashes",
	}
	for _, field := range expectedFields {
		if !strings.Contains(msg, field) {
			t.Errorf("expected error to contain %q, got: %s", field, msg)
		}
	}
}

func TestValidate_PartialFieldsMissing(t *testing.T) {
	cfg := &Config{
		Bungie: BungieConfig{
			APIKey: "key",
		},
		Discord: DiscordConfig{
			Token: "token",
		},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	// Should be missing: client_id, client_secret, channel_id, global_name, hashes
	shouldContain := []string{"bungie.client_id", "bungie.client_secret", "vendors.hashes"}
	shouldNotContain := []string{"bungie.api_key", "discord.token"}

	for _, field := range shouldContain {
		if !strings.Contains(msg, field) {
			t.Errorf("expected error to contain %q, got: %s", field, msg)
		}
	}
	for _, field := range shouldNotContain {
		if strings.Contains(msg, field) {
			t.Errorf("expected error to NOT contain %q, got: %s", field, msg)
		}
	}
}

func TestValidate_ReturnsSingleError(t *testing.T) {
	cfg := &Config{}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	// Should start with the prefix and list all fields in one message
	if !strings.HasPrefix(msg, "missing required config fields:") {
		t.Errorf("unexpected error prefix: %s", msg)
	}
	// All 7 fields should be in one error
	fieldCount := 0
	fields := []string{"bungie.api_key", "bungie.client_id", "bungie.client_secret",
		"discord.token", "discord.user_id", "destiny.global_name", "vendors.hashes"}
	for _, f := range fields {
		if strings.Contains(msg, f) {
			fieldCount++
		}
	}
	if fieldCount != 7 {
		t.Errorf("expected all 7 fields in single error, found %d: %s", fieldCount, msg)
	}
}
