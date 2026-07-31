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
		"2796748885",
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
