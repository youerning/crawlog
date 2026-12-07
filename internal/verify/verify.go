package verify

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

//go:embed ipranges/*.json
var embeddedIPRanges embed.FS

// Verifier upgrades a claimed crawler identity to verified using either a
// local snapshot of published IP ranges or reverse DNS.
type Verifier struct {
	dir  string
	rdns bool

	mu     sync.Mutex
	cache  map[string][]*net.IPNet
	loaded map[string]bool
}

func New(dir string, rdns bool) *Verifier {
	return &Verifier{
		dir:    dir,
		rdns:   rdns,
		cache:  map[string][]*net.IPNet{},
		loaded: map[string]bool{},
	}
}

// Verify returns the confidence and method for an IP. Verification always
// happens on the full IP, before any privacy truncation.
func (v *Verifier) Verify(ip, ipList, rdnsSuffix string) (string, string) {
	if ip == "" {
		return model.ConfidenceClaimed, ""
	}
	if ipList != "" && v.inSnapshot(ipList, ip) {
		return model.ConfidenceVerified, "ip_list"
	}
	if v.rdns && rdnsSuffix != "" && v.reverseDNS(ip, rdnsSuffix) {
		return model.ConfidenceVerified, "rdns"
	}
	return model.ConfidenceClaimed, ""
}

func (v *Verifier) inSnapshot(key, ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	for _, n := range v.snapshot(key) {
		if n.Contains(parsed) {
			return true
		}
	}
	return false
}

func (v *Verifier) snapshot(key string) []*net.IPNet {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.loaded[key] {
		return v.cache[key]
	}
	v.loaded[key] = true
	nets := snapshotNetsFromFile(filepath.Join(v.dir, key+".json"))
	if len(nets) == 0 {
		if data, err := embeddedIPRanges.ReadFile("ipranges/" + key + ".json"); err == nil {
			nets = netsFromPrefixes(ExtractCIDRs(data))
		}
	}
	v.cache[key] = nets
	return nets
}

func snapshotNetsFromFile(path string) []*net.IPNet {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return netsFromPrefixes(ExtractCIDRs(data))
}

func netsFromPrefixes(prefixes []string) []*net.IPNet {
	nets := make([]*net.IPNet, 0, len(prefixes))
	for _, p := range prefixes {
		if _, n, err := net.ParseCIDR(p); err == nil {
			nets = append(nets, n)
		}
	}
	return nets
}

func (v *Verifier) reverseDNS(ip, suffix string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err != nil {
		return false
	}
	suffix = strings.ToLower(strings.TrimSuffix(suffix, "."))
	for _, name := range names {
		name = strings.ToLower(strings.TrimSuffix(name, "."))
		if name == suffix || strings.HasSuffix(name, "."+suffix) {
			return true
		}
	}
	return false
}

// ExtractCIDRs recursively pulls IPv4/IPv6 prefixes or addresses out of any
// JSON shape. Vendors publish different structures; this keeps the fetcher
// resilient to their changes.
func ExtractCIDRs(data []byte) []string {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil
	}
	set := map[string]bool{}
	var walk func(any)
	walk = func(x any) {
		switch t := x.(type) {
		case string:
			s := strings.TrimSpace(t)
			if _, n, err := net.ParseCIDR(s); err == nil {
				set[n.String()] = true
				return
			}
			if ip := net.ParseIP(s); ip != nil {
				bits := 32
				if ip.To4() == nil {
					bits = 128
				}
				set[fmt.Sprintf("%s/%d", ip.String(), bits)] = true
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		case map[string]any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

var sources = map[string][]string{
	"openai-gptbot":       {"https://openai.com/gptbot.json"},
	"openai-searchbot":    {"https://openai.com/searchbot.json"},
	"openai-chatgpt-user": {"https://openai.com/chatgpt-user.json"},
	"anthropic":           {"https://claude.com/crawling/bots.json"},
	"perplexity-bot":      {"https://www.perplexity.ai/perplexitybot.json"},
	"perplexity-user":     {"https://www.perplexity.ai/perplexity-user.json"},
	"kimi": {
		"https://www.kimi.ai/policies/kimibot.json",
		"https://www.kimi.ai/policies/kimi-searchbot.json",
		"https://www.kimi.ai/policies/kimi-user.json",
	},
}

// SnapshotStatus describes the embedded and local snapshot for one provider.
type SnapshotStatus struct {
	Key               string
	EmbeddedUpdatedAt string
	EmbeddedCount     int
	LocalUpdatedAt    string
	LocalCount        int
	Sources           []string
}

// ProviderKeys returns the known snapshot keys in stable order.
func ProviderKeys() []string {
	keys := make([]string, 0, len(sources))
	for k := range sources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Status reports the embedded snapshot and the optional local override.
func Status(dir string) []SnapshotStatus {
	keys := ProviderKeys()
	out := make([]SnapshotStatus, 0, len(keys))
	for _, key := range keys {
		st := SnapshotStatus{Key: key, Sources: append([]string(nil), sources[key]...)}
		if data, err := embeddedIPRanges.ReadFile("ipranges/" + key + ".json"); err == nil {
			st.EmbeddedUpdatedAt, st.EmbeddedCount = snapshotMeta(data)
		}
		if dir != "" {
			if data, err := os.ReadFile(filepath.Join(dir, key+".json")); err == nil {
				st.LocalUpdatedAt, st.LocalCount = snapshotMeta(data)
			}
		}
		out = append(out, st)
	}
	return out
}

func snapshotMeta(data []byte) (string, int) {
	var meta struct {
		UpdatedAt string `json:"updated_at"`
	}
	_ = json.Unmarshal(data, &meta)
	return meta.UpdatedAt, len(ExtractCIDRs(data))
}

// Update fetches official IP-range documents and writes snapshots to dir.
func Update(dir string, out func(format string, args ...any)) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	keys := make([]string, 0, len(sources))
	for k := range sources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		all := map[string]bool{}
		for _, u := range sources[key] {
			req, err := http.NewRequest(http.MethodGet, u, nil)
			if err != nil {
				out("  %-18s %v\n", key, err)
				continue
			}
			req.Header.Set("User-Agent", "crawlog/0.1 (+https://github.com/youerning/crawlog)")
			resp, err := client.Do(req)
			if err != nil {
				out("  %-18s fetch %s: %v\n", key, u, err)
				continue
			}
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			if readErr != nil {
				out("  %-18s read %s: %v\n", key, u, readErr)
				continue
			}
			for _, p := range ExtractCIDRs(body) {
				all[p] = true
			}
		}
		if len(all) == 0 {
			out("  %-18s no prefixes found, keeping existing snapshot\n", key)
			continue
		}
		prefixes := make([]string, 0, len(all))
		for p := range all {
			prefixes = append(prefixes, p)
		}
		sort.Strings(prefixes)
		payload, _ := json.MarshalIndent(map[string]any{
			"updated_at": time.Now().UTC().Format(time.RFC3339),
			"sources":    sources[key],
			"prefixes":   prefixes,
		}, "", "  ")
		path := filepath.Join(dir, key+".json")
		if err := os.WriteFile(path, payload, 0o644); err != nil {
			out("  %-18s write %s: %v\n", key, path, err)
			continue
		}
		out("  %-18s %d prefixes -> %s\n", key, len(prefixes), path)
	}
	return nil
}
