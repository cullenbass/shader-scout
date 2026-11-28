package main

import (
	"os"
	"strings"
	"testing"

	"github.com/cullenbass/shader-scout/internal/config"
	"github.com/cullenbass/shader-scout/internal/scout"
)

// writeTestConfig writes a minimal valid config to a temp path and returns it.
func writeTestConfig(t *testing.T) string {
	t.Helper()
	path := t.TempDir() + "/config.toml"
	if err := config.WriteTemplate(path); err != nil {
		t.Fatalf("failed to write config template: %v", err)
	}
	return path
}

func TestApplyIgnoreModeWritesIgnoreList(t *testing.T) {
	path := writeTestConfig(t)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	alerts := []scout.ShaderAlert{
		{ItemHash: 2640469514, Name: "Tonic Chrome", VendorName: "Eververse Bright Dust Shaders"},
		{ItemHash: 1207291321, Name: "Exotic Shader", VendorName: "Eververse Bright Dust Shaders"},
		{ItemHash: 2640469514, Name: "Tonic Chrome", VendorName: "Ada-1"},
	}

	if err := applyIgnoreMode(path, cfg, alerts); err != nil {
		t.Fatalf("applyIgnoreMode failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}
	content := string(data)
	for _, want := range []string{"[[shaders.ignore]]", "item_hash = 2640469514", "name = 'Tonic Chrome'", "item_hash = 1207291321"} {
		if !strings.Contains(content, want) {
			t.Errorf("config missing %q\ngot:\n%s", want, content)
		}
	}

	// Reload from disk: the ignore list survives, and the secrets are intact.
	reloaded, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(reloaded.Shaders.Ignore) != 2 {
		t.Fatalf("expected 2 ignore entries on disk, got %d: %+v", len(reloaded.Shaders.Ignore), reloaded.Shaders.Ignore)
	}
	if reloaded.Bungie.APIKey != "your-bungie-api-key" {
		t.Errorf("rewrite clobbered other config sections: %+v", reloaded.Bungie)
	}
	if !reloaded.IgnoredHashSet()[2640469514] {
		t.Error("reloaded ignore set missing Tonic Chrome")
	}
}

func TestApplyIgnoreModeIsIdempotent(t *testing.T) {
	path := writeTestConfig(t)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	alerts := []scout.ShaderAlert{{ItemHash: 1, Name: "Tonic Chrome", VendorName: "Ada-1"}}
	if err := applyIgnoreMode(path, cfg, alerts); err != nil {
		t.Fatalf("first applyIgnoreMode failed: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}

	// Second run with the same shaders must leave the file byte-identical.
	if err := applyIgnoreMode(path, cfg, alerts); err != nil {
		t.Fatalf("second applyIgnoreMode failed: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}
	if string(before) != string(after) {
		t.Errorf("config changed on a no-op ignore run\nbefore:\n%s\nafter:\n%s", before, after)
	}

	// A brand new shader is appended to the existing list.
	if err := applyIgnoreMode(path, cfg, []scout.ShaderAlert{{ItemHash: 2, Name: "Exotic Shader", VendorName: "Ada-1"}}); err != nil {
		t.Fatalf("applyIgnoreMode for new shader failed: %v", err)
	}
	reloaded, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(reloaded.Shaders.Ignore) != 2 {
		t.Errorf("expected 2 ignore entries, got %d: %+v", len(reloaded.Shaders.Ignore), reloaded.Shaders.Ignore)
	}
}

func TestApplyIgnoreModeNoAlerts(t *testing.T) {
	path := writeTestConfig(t)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}

	if err := applyIgnoreMode(path, cfg, nil); err != nil {
		t.Fatalf("applyIgnoreMode with no alerts failed: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}
	if string(before) != string(after) {
		t.Error("config was rewritten even though no shaders were found")
	}
}
