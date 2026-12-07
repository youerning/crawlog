package pipeline

import (
	"testing"
	"time"

	"github.com/youerning/crawlog/internal/classify"
	"github.com/youerning/crawlog/internal/config"
	"github.com/youerning/crawlog/internal/model"
)

func TestBuildPrivacyAndPageview(t *testing.T) {
	cfg := config.Defaults()
	cfg.Timezone = "Asia/Shanghai"
	cfg.Privacy.IPMode = "truncate"
	rules, err := classify.Load()
	if err != nil {
		t.Fatal(err)
	}
	en := New(cfg, rules, "test-salt")
	ts := time.Date(2026, 12, 7, 1, 43, 42, 0, time.UTC)
	raw := &model.RawHit{
		TS: ts, Host: "www.example.com", Path: "/", Method: "GET", Status: 200,
		IP: "203.0.113.77", UA: "Mozilla/5.0", Referer: "",
	}
	e := en.Build(raw, "")
	if e.IP != "203.0.113.0" {
		t.Fatalf("IP not truncated: %s", e.IP)
	}
	if !e.IsPageview {
		t.Fatal("expected pageview")
	}
	if e.Day != "2026-12-07" || e.Hour != 9 {
		t.Fatalf("timezone day/hour = %s/%d", e.Day, e.Hour)
	}

	raw.Path = "/_nuxt/app.js"
	e = en.Build(raw, "")
	if e.IsPageview {
		t.Fatal("asset should not be a pageview")
	}

	raw.Path = "/"
	raw.UA = "Gatus/1.0"
	e = en.Build(raw, "")
	if !e.IsNoise || e.IsPageview {
		t.Fatal("Gatus should be noise and not a pageview")
	}
}
