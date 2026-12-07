package verify

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedSnapshots(t *testing.T) {
	for _, key := range ProviderKeys() {
		data, err := embeddedIPRanges.ReadFile("ipranges/" + key + ".json")
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		var meta struct {
			UpdatedAt string   `json:"updated_at"`
			Sources   []string `json:"sources"`
			Prefixes  []string `json:"prefixes"`
		}
		if err := json.Unmarshal(data, &meta); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if meta.UpdatedAt == "" || len(meta.Sources) == 0 || len(meta.Prefixes) == 0 {
			t.Fatalf("%s: incomplete snapshot: %+v", key, meta)
		}
	}
}

func TestFallbackToEmbedded(t *testing.T) {
	v := New(t.TempDir(), false)
	data, err := embeddedIPRanges.ReadFile("ipranges/openai-gptbot.json")
	if err != nil {
		t.Fatal(err)
	}
	prefixes := ExtractCIDRs(data)
	_, network, err := net.ParseCIDR(prefixes[0])
	if err != nil {
		t.Fatal(err)
	}
	if !v.inSnapshot("openai-gptbot", network.IP.String()) {
		t.Fatalf("embedded prefix %s not matched", prefixes[0])
	}
}

func TestLocalOverridesEmbedded(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "openai-gptbot.json"),
		[]byte(`{"updated_at":"2026-12-07T00:00:00Z","prefixes":["192.0.2.0/24"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	v := New(dir, false)
	if !v.inSnapshot("openai-gptbot", "192.0.2.10") {
		t.Fatal("local prefix not matched")
	}
	if v.inSnapshot("openai-gptbot", "132.196.86.1") {
		t.Fatal("embedded prefix should be shadowed by the local snapshot")
	}
}

func TestPerplexitySnapshots(t *testing.T) {
	v := New(t.TempDir(), false)
	if !v.inSnapshot("perplexity-bot", "107.20.236.150") {
		t.Fatal("perplexity-bot prefix not matched")
	}
	if !v.inSnapshot("perplexity-user", "18.97.43.80") {
		t.Fatal("perplexity-user prefix not matched")
	}
}

func TestStatus(t *testing.T) {
	dir := t.TempDir()
	statuses := Status(dir)
	var bot *SnapshotStatus
	for i := range statuses {
		if statuses[i].Key == "perplexity-bot" {
			bot = &statuses[i]
		}
	}
	if bot == nil {
		t.Fatal("perplexity-bot missing from status")
	}
	if bot.EmbeddedCount != 21 || bot.LocalCount != 0 {
		t.Fatalf("unexpected status: %+v", *bot)
	}
}
