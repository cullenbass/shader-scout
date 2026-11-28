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

func TestIgnoredHashSet(t *testing.T) {
	cfg := &Config{
		Shaders: ShadersConfig{
			Ignore: []IgnoredShader{
				{ItemHash: 2640469514, Name: "Tonic Chrome"},
				{ItemHash: 1207291321, Name: "Exotic Shader"},
				{ItemHash: 0, Name: "hand-written placeholder"},
			},
		},
	}

	set := cfg.IgnoredHashSet()
	if len(set) != 2 {
		t.Fatalf("expected 2 ignored hashes (zero hash skipped), got %d: %v", len(set), set)
	}
	if !set[2640469514] || !set[1207291321] {
		t.Errorf("expected both real hashes present, got %v", set)
	}
	if set[0] {
		t.Error("zero item hash should not be part of the ignore set")
	}
}

func TestAddIgnored(t *testing.T) {
	cfg := &Config{
		Shaders: ShadersConfig{
			Ignore: []IgnoredShader{{ItemHash: 1, Name: "Already Ignored"}},
		},
	}

	added := cfg.AddIgnored([]IgnoredShader{
		{ItemHash: 2, Name: "Tonic Chrome"},
		{ItemHash: 1, Name: "Already Ignored"}, // duplicate hash: skipped
		{ItemHash: 3, Name: "Exotic Shader"},
		{ItemHash: 0, Name: "Invalid"}, // zero hash: skipped
	})

	if len(added) != 2 {
		t.Fatalf("expected 2 newly added entries, got %d: %+v", len(added), added)
	}
	if len(cfg.Shaders.Ignore) != 3 {
		t.Fatalf("expected 3 total ignore entries, got %d: %+v", len(cfg.Shaders.Ignore), cfg.Shaders.Ignore)
	}

	// Sorted by name: Already Ignored, Exotic Shader, Tonic Chrome
	want := []string{"Already Ignored", "Exotic Shader", "Tonic Chrome"}
	for i, w := range want {
		if cfg.Shaders.Ignore[i].Name != w {
			t.Errorf("entry %d: expected name %q, got %q", i, w, cfg.Shaders.Ignore[i].Name)
		}
	}

	// Re-adding the same entries is a no-op and leaves the list untouched.
	if again := cfg.AddIgnored([]IgnoredShader{{ItemHash: 2, Name: "Tonic Chrome"}}); again != nil {
		t.Errorf("expected nil for a no-op add, got %+v", again)
	}
	if len(cfg.Shaders.Ignore) != 3 {
		t.Errorf("no-op add changed the list length: %d", len(cfg.Shaders.Ignore))
	}
}

func TestIgnoreListSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/config.toml"

	cfg := &Config{
		Bungie:  BungieConfig{APIKey: "key", ClientID: 1, ClientSecret: "secret"},
		Discord: DiscordConfig{Token: "token", UserID: "ch"},
		Destiny: DestinyConfig{GlobalName: "Player#1234"},
		Vendors: VendorsConfig{Hashes: []uint{350061650}},
	}
	cfg.AddIgnored([]IgnoredShader{
		{ItemHash: 2640469514, Name: "Tonic Chrome"},
		{ItemHash: 1207291321, Name: "Exotic Shader"},
	})

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	content := string(data)
	for _, want := range []string{"item_hash = 2640469514", "name = 'Tonic Chrome'"} {
		if !strings.Contains(content, want) {
			t.Errorf("saved config missing %q\ngot:\n%s", want, content)
		}
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(loaded.Shaders.Ignore) != 2 {
		t.Fatalf("expected 2 ignore entries after round-trip, got %d: %+v", len(loaded.Shaders.Ignore), loaded.Shaders.Ignore)
	}
	set := loaded.IgnoredHashSet()
	if !set[2640469514] || !set[1207291321] {
		t.Errorf("round-trip lost hashes, got %v", set)
	}

	// Saving refreshed OAuth tokens (which rewrites the whole file) must not
	// drop the ignore list.
	loaded.Bungie.OAuthAccessToken = "fresh"
	if err := Save(path, loaded); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(again.Shaders.Ignore) != 2 {
		t.Errorf("ignore list lost on rewrite, got %+v", again.Shaders.Ignore)
	}
}
