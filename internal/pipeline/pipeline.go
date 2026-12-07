package pipeline

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net"
	"strings"

	"github.com/youerning/crawlog/internal/classify"
	"github.com/youerning/crawlog/internal/config"
	"github.com/youerning/crawlog/internal/model"
	"github.com/youerning/crawlog/internal/store"
	"github.com/youerning/crawlog/internal/verify"
)

// Enricher turns a raw access-log hit into a normalized, classified event.
type Enricher struct {
	cfg      *config.Config
	rules    *classify.RuleSet
	noise    *classify.NoiseMatcher
	self     *config.SelfMatcher
	verifier *verify.Verifier
	salt     string
}

func New(cfg *config.Config, rules *classify.RuleSet, salt string) *Enricher {
	return &Enricher{
		cfg:      cfg,
		rules:    rules,
		noise:    classify.NewNoiseMatcher(cfg.Noise.UAs, cfg.Noise.Paths),
		self:     cfg.NewSelfMatcher(),
		verifier: verify.New(cfg.Verify.SnapshotDir, cfg.Verify.RDNS),
		salt:     salt,
	}
}

// Build creates an event. siteOverride is used for formats without a Host
// header (nginx combined). An empty host falls back to the override.
func (e *Enricher) Build(raw *model.RawHit, siteOverride string) model.Event {
	site := e.cfg.SiteFor(raw.Host)
	if raw.Host == "" && siteOverride != "" {
		site = e.cfg.SiteFor(siteOverride)
	}
	loc := e.cfg.Location(site)
	local := raw.TS.In(loc)

	ref := classify.ParseReferer(raw.Referer)
	cls := e.rules.Classify(raw.UA, raw.Referer, raw.Path, ref.Params)

	confidence := ""
	verifyMethod := ""
	if cls.RuleID != "" {
		confidence = model.ConfidenceClaimed
		if c, m := e.verifier.Verify(raw.IP, cls.VerifyIPList, cls.VerifyRDNS); c == model.ConfidenceVerified {
			confidence, verifyMethod = c, m
		}
	}

	isNoise := e.noise.Match(raw.UA, raw.Path)
	isAsset := classify.IsAssetPath(raw.Path)
	isSelf := e.self.Match(raw.IP, raw.UA)
	isPageview := classify.IsPageview(raw.Method, raw.Status, isNoise, isAsset, raw.Path)

	return model.Event{
		TS:             raw.TS.UTC(),
		Day:            local.Format("2006-01-02"),
		Hour:           local.Hour(),
		Site:           site.Name,
		Host:           raw.Host,
		Path:           raw.Path,
		PathNorm:       normalizePath(raw.Path),
		Method:         raw.Method,
		Status:         raw.Status,
		Bytes:          raw.Bytes,
		DurationUS:     raw.Duration.Microseconds(),
		IP:             privateIP(raw.IP, e.cfg.IPModeFor(site)),
		IPHash:         store.Hash(e.salt, raw.IP),
		UA:             raw.UA,
		UAHash:         store.Hash(e.salt, raw.UA),
		Referer:        ref.Normalized,
		RefererHost:    ref.Host,
		ReferralSource: ref.Source,
		ReferralKind:   ref.Kind,
		RefererParams:  ref.ParamsJSON,
		Kind:           cls.Kind,
		Vendor:         cls.Vendor,
		Product:        cls.Product,
		Confidence:     confidence,
		VerifyMethod:   verifyMethod,
		RuleID:         cls.RuleID,
		RulesVersion:   e.rules.Version,
		IsNoise:        isNoise,
		IsAsset:        isAsset,
		IsPageview:     isPageview,
		IsSelf:         isSelf,
		DedupeKey:      dedupeKey(raw),
		RawFile:        raw.File,
		RawLine:        raw.Line,
	}
}

func dedupeKey(r *model.RawHit) string {
	h := sha1.New()
	fmt.Fprintf(h, "%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s",
		r.TS.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
		r.IP, r.Host, r.Path, r.Method, r.UA, r.Referer)
	return hex.EncodeToString(h.Sum(nil))
}

// privateIP applies the site's privacy mode. Verification already used the
// full address before this point.
func privateIP(ip, mode string) string {
	switch mode {
	case "raw":
		return ip
	case "hash":
		return ""
	default:
		return truncateIP(ip)
	}
}

func truncateIP(ip string) string {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return ip
	}
	if v4 := parsed.To4(); v4 != nil {
		return fmt.Sprintf("%d.%d.%d.0", v4[0], v4[1], v4[2])
	}
	return parsed.Mask(net.CIDRMask(48, 128)).String()
}

func normalizePath(p string) string {
	if i := strings.IndexByte(p, '?'); i >= 0 {
		p = p[:i]
	}
	if i := strings.IndexByte(p, '#'); i >= 0 {
		p = p[:i]
	}
	if p == "" {
		return "/"
	}
	return p
}
