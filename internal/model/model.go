package model

import "time"

// Client kinds. These describe the client, not the traffic source; an AI
// referral is a property of Referer and is recorded separately.
const (
	KindAICrawler  = "ai_crawler"  // training / indexing crawler
	KindAIFetcher  = "ai_fetcher"  // user-triggered fetcher
	KindAIAgent    = "ai_agent"    // tool-calling agent / MCP client
	KindAIApp      = "ai_app"      // AI app in-app browser
	KindOtherInApp = "other_inapp" // non-AI in-app browser or unknown WebView
	KindOtherBot   = "other_bot"
	KindHuman      = "human"
	KindUnknown    = "unknown"
)

// Confidence levels.
const (
	ConfidenceClaimed    = "claimed"
	ConfidenceVerified   = "verified"
	ConfidenceFirstParty = "first_party"
)

// RawHit is a single parsed access-log line before enrichment.
type RawHit struct {
	TS       time.Time
	Host     string
	Path     string
	Method   string
	Status   int
	Bytes    int64
	Duration time.Duration
	IP       string
	UA       string
	Referer  string
	Scheme   string
	Protocol string
	File     string
	Line     int
}

// Classification is the output of the rules engine before IP verification.
type Classification struct {
	Kind    string
	Vendor  string
	Product string
	RuleID  string
	// VerifyIPList is a snapshot key such as "openai-gptbot".
	VerifyIPList string
	// VerifyRDNS is a DNS suffix such as "googlebot.com".
	VerifyRDNS string
}

// Event is a normalized, classified request ready for storage.
type Event struct {
	TS         time.Time
	Day        string
	Hour       int
	Site       string
	Host       string
	Path       string
	PathNorm   string
	Method     string
	Status     int
	Bytes      int64
	DurationUS int64

	IP     string
	IPHash string

	UA     string
	UAHash string

	Referer        string
	RefererHost    string
	ReferralSource string
	ReferralKind   string
	RefererParams  string

	Kind         string
	Vendor       string
	Product      string
	Confidence   string
	VerifyMethod string
	RuleID       string
	RulesVersion string

	IsNoise    bool
	IsAsset    bool
	IsPageview bool
	IsSelf     bool

	DedupeKey string
	RawFile   string
	RawLine   int
}

// IsAI reports whether the kind belongs to the AI family.
func IsAI(kind string) bool {
	switch kind {
	case KindAICrawler, KindAIFetcher, KindAIAgent, KindAIApp:
		return true
	}
	return false
}
