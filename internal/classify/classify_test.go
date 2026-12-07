package classify

import (
	"testing"

	"github.com/youerning/crawlog/internal/model"
)

const doubaoUA = "Mozilla/5.0 (Linux; Android 16; 2407FRK8EC Build/BP2A.250605.031.A3; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/143.0.7499.192 Mobile Safari/537.36;AppTheme/light;doubao;AppName/doubao IsPreInstallApp/0"

func TestAIRules(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		ua   string
		kind string
		want string
	}{
		{"doubao", doubaoUA, model.KindAIApp, "Doubao"},
		{"gptbot", "Mozilla/5.0; compatible; GPTBot/1.4; +https://openai.com/gptbot", model.KindAICrawler, "GPTBot"},
		{"chatgpt-user", "Mozilla/5.0; compatible; ChatGPT-User/1.0; +https://openai.com/bot", model.KindAIFetcher, "ChatGPT-User"},
		{"perplexity", "Mozilla/5.0 (compatible; PerplexityBot/1.0; +https://perplexity.ai/perplexitybot)", model.KindAICrawler, "PerplexityBot"},
		{"workbuddy", "WorkBuddy/5.12.3", model.KindAIAgent, "WorkBuddy"},
		{"generic webview", "Mozilla/5.0 (Linux; Android 16; 2407FRK8EC; wv) AppleWebKit/537.36 Version/4.0 Chrome/143.0.7499.192 Mobile Safari/537.36", model.KindOtherInApp, "Unknown WebView"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := rs.Classify(tc.ua, "", "/", nil)
			if got.Kind != tc.kind || got.Product != tc.want {
				t.Fatalf("got %s/%s, want %s/%s", got.Kind, got.Product, tc.kind, tc.want)
			}
		})
	}
}

func TestDoubaoXBridgeReferer(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	ref := "https://www.example.com/?use_xbridge3=true&loader_name=forest&need_sec_link=1&sec_link_scene=im&theme=light"
	info := ParseReferer(ref)
	if info.Source != "Doubao" || info.Kind != "ai" {
		t.Fatalf("referer source = %q/%q", info.Source, info.Kind)
	}
	// A token-stripped WebView should still be attributed via XBridge.
	ua := "Mozilla/5.0 (Linux; Android 16; 2407FRK8EC; wv) AppleWebKit/537.36 Version/4.0 Chrome/143.0.7499.192 Mobile Safari/537.36"
	got := rs.Classify(ua, ref, "/", info.Params)
	if got.Kind != model.KindAIApp || got.Product != "Doubao" {
		t.Fatalf("got %s/%s", got.Kind, got.Product)
	}
}

func TestUTMSource(t *testing.T) {
	info := ParseReferer("https://www.example.com/download?utm_source=chatgpt.com")
	if info.Source != "ChatGPT" || info.Kind != "ai" {
		t.Fatalf("got %q/%q", info.Source, info.Kind)
	}
}

func TestNoiseAndPageview(t *testing.T) {
	n := NewNoiseMatcher(nil, nil)
	if !n.Match("Gatus/1.0", "/") {
		t.Fatal("Gatus should be noise")
	}
	if !n.Match("curl/8.5.0", "/healthz") {
		t.Fatal("/healthz should be noise")
	}
	if n.Match("Mozilla/5.0", "/about") {
		t.Fatal("/about should not be noise")
	}
	if IsPageview("GET", 200, false, false, "/about") != true {
		t.Fatal("/about should be a pageview")
	}
	if IsPageview("GET", 200, false, true, "/app.css") {
		t.Fatal("assets are not pageviews")
	}
	if IsPageview("POST", 200, false, false, "/about") {
		t.Fatal("POST is not a pageview")
	}
	if IsPageview("GET", 200, false, false, "/api/mcp") {
		t.Fatal("API paths are not pageviews")
	}
}
