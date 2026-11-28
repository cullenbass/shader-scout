package scout

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/cullenbass/shader-scout/internal/bungie"
	"github.com/cullenbass/shader-scout/internal/config"
)

// --- manifest stub -------------------------------------------------------
//
// Manifest lookups go through the Bungie manifest endpoint, so tests install a
// canned RoundTripper instead of hitting the live API.

var manifestHashPath = regexp.MustCompile(`DestinyInventoryItemDefinition/(\d+)/`)

type stubManifestTransport struct {
	defs map[uint32]bungie.DestinyInventoryItemDefinition
}

func (s *stubManifestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	m := manifestHashPath.FindStringSubmatch(req.URL.Path)
	if m == nil {
		return canned(`{"ErrorCode": 22, "ErrorStatus": "NotFound"}`), nil
	}
	hash, err := strconv.ParseUint(m[1], 10, 32)
	if err != nil {
		return canned(`{"ErrorCode": 22, "ErrorStatus": "NotFound"}`), nil
	}
	def, ok := s.defs[uint32(hash)]
	if !ok {
		// Unknown hash: a Bungie error makes ManifestCache cache a nil definition.
		return canned(`{"ErrorCode": 22, "ErrorStatus": "NotFound"}`), nil
	}
	body, err := json.Marshal(map[string]any{"ErrorCode": 1, "Response": def})
	if err != nil {
		return nil, err
	}
	return canned(string(body)), nil
}

func canned(body string) *http.Response {
	return &http.Response{
		StatusCode: 200,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func shaderDef(itemHash, collectibleHash uint32, name string) bungie.DestinyInventoryItemDefinition {
	return bungie.DestinyInventoryItemDefinition{
		ItemHash:           itemHash,
		ItemCategoryHashes: []uint32{bungie.ShaderCategoryHash},
		CollectibleHash:    collectibleHash,
		DisplayProperties:  bungie.DestinyDisplayProperties{Name: name},
	}
}

// --- ignore-list membership ---------------------------------------------

// TestIgnoreListOnlyReachesUnownedShaders pins the core guarantee: only shaders
// the tool reports as unowned (neither in inventory nor collected account-wide)
// can ever reach the config ignore list. Collected shaders are filtered out
// upstream in CheckVendor, so --ignore has nothing to write for them.
func TestIgnoreListOnlyReachesUnownedShaders(t *testing.T) {
	const (
		collectedHash   uint32 = 100 // in the Collections UI, already collected
		inInventoryHash uint32 = 200 // physically sitting in inventory/vault
		unownedHash     uint32 = 300 // neither: the one that should be ignorable
	)

	stub := &stubManifestTransport{defs: map[uint32]bungie.DestinyInventoryItemDefinition{
		collectedHash:   shaderDef(collectedHash, 9001, "Already Collected Shader"),
		inInventoryHash: shaderDef(inInventoryHash, 9002, "In Inventory Shader"),
		unownedHash:     shaderDef(unownedHash, 9003, "The Unowned One"),
	}}
	client := bungie.NewClient("test-key", &http.Client{Transport: stub})
	mc := bungie.NewManifestCache(client)

	s := NewScout(client, mc)
	s.OwnedShaders = map[uint32]bool{inInventoryHash: true}
	// Collected set is keyed by collectible hash, as the profile component 800 is.
	collected := map[uint32]bool{9001: true}

	sales := []bungie.ShaderSale{
		{ItemHash: collectedHash, Name: "Already Collected Shader"},
		{ItemHash: inInventoryHash, Name: "In Inventory Shader"},
		{ItemHash: unownedHash, Name: "The Unowned One"},
	}

	alerts := CheckVendor(s, bungie.AdaVendorHash, "Ada-1", sales, collected)
	if len(alerts) != 1 || alerts[0].ItemHash != unownedHash {
		t.Fatalf("expected only the unowned shader to alert, got %+v", alerts)
	}

	// Feed that alert list through the --ignore path.
	cfg := &config.Config{}
	added := cfg.AddIgnored(IgnoreEntries(alerts))

	if len(added) != 1 || added[0].ItemHash != unownedHash {
		t.Fatalf("expected only the unowned shader on the ignore list, got %+v", added)
	}
	if len(cfg.Shaders.Ignore) != 1 {
		t.Fatalf("expected exactly 1 ignore entry, got %+v", cfg.Shaders.Ignore)
	}
	if cfg.Shaders.Ignore[0].Name != "The Unowned One" {
		t.Errorf("expected the shader name to be recorded, got %q", cfg.Shaders.Ignore[0].Name)
	}
	if cfg.IgnoredHashSet()[collectedHash] || cfg.IgnoredHashSet()[inInventoryHash] {
		t.Errorf("collected/owned shaders must never be ignored, got %v", cfg.Shaders.Ignore)
	}

	// And a normal run now notifies for nothing: the unowned shader is muted,
	// the collected ones were never alerts in the first place.
	toNotify, skipped := PartitionIgnored(alerts, cfg.IgnoredHashSet())
	if len(toNotify) != 0 || len(skipped) != 1 {
		t.Errorf("expected the unowned shader muted, got notify=%+v skipped=%+v", toNotify, skipped)
	}
}

// TestCheckVendorIgnoresShadersWithoutCollectibleEntry documents the one
// blurry case: a shader with no collectibleHash (legacy shaders absent from the
// Collections UI) can never be marked collected, so it always alerts — and is
// therefore always eligible for --ignore.
func TestCheckVendorIgnoresShadersWithoutCollectibleEntry(t *testing.T) {
	const legacyHash uint32 = 400

	stub := &stubManifestTransport{defs: map[uint32]bungie.DestinyInventoryItemDefinition{
		legacyHash: shaderDef(legacyHash, 0, "Legacy Shader"), // no collectibleHash
	}}
	client := bungie.NewClient("test-key", &http.Client{Transport: stub})
	s := NewScout(client, bungie.NewManifestCache(client))

	alerts := CheckVendor(s, bungie.AdaVendorHash, "Ada-1",
		[]bungie.ShaderSale{{ItemHash: legacyHash, Name: "Legacy Shader"}},
		map[uint32]bool{9001: true})

	if len(alerts) != 1 || alerts[0].ItemHash != legacyHash {
		t.Fatalf("expected the legacy shader to alert, got %+v", alerts)
	}
}

func TestLogSkipped(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() { log.SetOutput(os.Stderr) }()

	LogSkipped([]ShaderAlert{
		{ItemHash: 1, Name: "Tonic Chrome", VendorName: "Eververse"},
		{ItemHash: 1, Name: "Tonic Chrome", VendorName: "Ada-1"},
		{ItemHash: 2, VendorName: "Ada-1"},
	})

	got := buf.String()
	want := []string{
		// Same shader at two vendors collapses into one line listing both.
		"INFO: Seen, but ignored (on ignore list): Tonic Chrome at Eververse, Ada-1",
		// Unnamed shaders fall back to the hash.
		"INFO: Seen, but ignored (on ignore list): Shader #2 at Ada-1",
	}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("expected log line %q, got:\n%s", w, got)
		}
	}
	if lines := strings.Count(strings.TrimSpace(got), "\n"); lines != 1 {
		t.Errorf("expected exactly 2 log lines, got %d:\n%s", lines+1, got)
	}

	// Nothing skipped means nothing logged.
	buf.Reset()
	LogSkipped(nil)
	if buf.Len() != 0 {
		t.Errorf("expected no output for empty skip list, got %q", buf.String())
	}
}

func TestPartitionIgnored(t *testing.T) {
	alerts := []ShaderAlert{
		{ItemHash: 1, Name: "Tonic Chrome", VendorName: "Eververse"},
		{ItemHash: 2, Name: "Exotic Shader", VendorName: "Eververse"},
		{ItemHash: 3, Name: "Blue Shader", VendorName: "Ada-1"},
	}
	ignored := map[uint32]bool{2: true}

	toNotify, skipped := PartitionIgnored(alerts, ignored)

	if len(toNotify) != 2 {
		t.Fatalf("expected 2 alerts to notify, got %d: %+v", len(toNotify), toNotify)
	}
	if len(skipped) != 1 || skipped[0].ItemHash != 2 {
		t.Fatalf("expected shader 2 to be skipped, got %+v", skipped)
	}

	// An empty ignore set passes everything through.
	toNotify, skipped = PartitionIgnored(alerts, map[uint32]bool{})
	if len(toNotify) != 3 || skipped != nil {
		t.Errorf("expected all 3 alerts notified with empty ignore set, got %d notify / %d skipped", len(toNotify), len(skipped))
	}

	// Everything ignored: nothing to notify, and the caller logs the sightings.
	toNotify, skipped = PartitionIgnored(alerts, map[uint32]bool{1: true, 2: true, 3: true})
	if toNotify != nil {
		t.Errorf("expected nothing to notify, got %+v", toNotify)
	}
	if len(skipped) != 3 {
		t.Errorf("expected 3 skipped, got %d", len(skipped))
	}
}

func TestIgnoreEntries(t *testing.T) {
	alerts := []ShaderAlert{
		{ItemHash: 1, Name: "Tonic Chrome", VendorName: "Eververse"},
		{ItemHash: 1, Name: "Tonic Chrome", VendorName: "Ada-1"}, // same shader, second vendor
		{ItemHash: 2, Name: "Exotic Shader", VendorName: "Eververse"},
		{ItemHash: 0, Name: "Bogus", VendorName: "Nowhere"}, // zero hash: dropped
	}

	entries := IgnoreEntries(alerts)

	if len(entries) != 2 {
		t.Fatalf("expected 2 deduplicated entries, got %d: %+v", len(entries), entries)
	}
	if entries[0].ItemHash != 1 || entries[0].Name != "Tonic Chrome" {
		t.Errorf("unexpected first entry: %+v", entries[0])
	}
	if entries[1].ItemHash != 2 {
		t.Errorf("unexpected second entry: %+v", entries[1])
	}

	// A shader with no manifest name still gets a hash-based label so the
	// config entry stays readable.
	unnamed := IgnoreEntries([]ShaderAlert{{ItemHash: 7, VendorName: "Ada-1"}})
	if len(unnamed) != 1 || unnamed[0].Name != "Shader #7" {
		t.Errorf("expected fallback name 'Shader #7', got %+v", unnamed)
	}
}

// TestIgnoreEntriesFeedAddIgnored covers the --ignore path end to end: every
// unowned shader becomes an ignore entry, and re-running adds nothing new.
func TestIgnoreEntriesFeedAddIgnored(t *testing.T) {
	cfg := &config.Config{}
	alerts := []ShaderAlert{
		{ItemHash: 10, Name: "Tonic Chrome", VendorName: "Eververse"},
		{ItemHash: 11, Name: "Exotic Shader", VendorName: "Eververse"},
	}

	if added := cfg.AddIgnored(IgnoreEntries(alerts)); len(added) != 2 {
		t.Fatalf("expected 2 entries added on first run, got %d", len(added))
	}
	if added := cfg.AddIgnored(IgnoreEntries(alerts)); added != nil {
		t.Errorf("expected second run to add nothing, got %+v", added)
	}

	set := cfg.IgnoredHashSet()
	if !set[10] || !set[11] {
		t.Errorf("expected both shaders ignored, got %v", set)
	}

	// A third shader is the only thing a later run reports.
	later := []ShaderAlert{{ItemHash: 12, Name: "New Shader", VendorName: "Ada-1"}}
	added := cfg.AddIgnored(IgnoreEntries(later))
	if len(added) != 1 || added[0].ItemHash != 12 {
		t.Errorf("expected only the new shader added, got %+v", added)
	}
}
