package classify

import (
	_ "embed"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/youerning/crawlog/internal/model"
	"gopkg.in/yaml.v3"
)

//go:embed rules.yaml
var defaultRules []byte

type RuleSet struct {
	Version string `yaml:"version"`
	Rules   []Rule `yaml:"rules"`

	compiled []compiledRule
}

type Rule struct {
	ID      string `yaml:"id"`
	Vendor  string `yaml:"vendor"`
	Product string `yaml:"product"`
	Kind    string `yaml:"kind"`
	Source  string `yaml:"source"`
	Match   Match  `yaml:"match"`
	Verify  Verify `yaml:"verify"`
}

type Match struct {
	UAContains      []string `yaml:"ua_contains"`
	UARegex         string   `yaml:"ua_regex"`
	RefererContains []string `yaml:"referer_contains"`
	RefererRegex    string   `yaml:"referer_regex"`
	RefererParam    string   `yaml:"referer_param"`
	PathRegex       string   `yaml:"path_regex"`
}

type Verify struct {
	IPList string `yaml:"ip_list"`
	RDNS   string `yaml:"rdns"`
}

type compiledRule struct {
	rule            Rule
	uaRe            *regexp.Regexp
	refererRe       *regexp.Regexp
	pathRe          *regexp.Regexp
	uaContains      []string
	refererContains []string
	refererParam    string
}

var genericBotRe = regexp.MustCompile(`(?i)(bot|spider|crawler|slurp|archiver|scanner|inspect|headlesschrome|curl/|wget/|python-|go-http-client|okhttp|java/|libwww|httpclient|requests/|externalhit|infrawatch)`)

var webviewRe = regexp.MustCompile(`(?i)(;\s*wv\)|Android WebView)`)

// Load parses the embedded rules and optional user overrides. User rules are
// matched first, so a custom rule can override a built-in by using the same id.
func Load(extraFiles ...string) (*RuleSet, error) {
	rs := &RuleSet{}
	if err := yaml.Unmarshal(defaultRules, rs); err != nil {
		return nil, fmt.Errorf("parse embedded rules: %w", err)
	}
	if len(extraFiles) == 0 {
		return rs, rs.compile()
	}

	var custom []Rule
	for _, path := range extraFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var extra RuleSet
		if err := yaml.Unmarshal(data, &extra); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		custom = append(custom, extra.Rules...)
	}
	if len(custom) > 0 {
		byID := make(map[string]bool, len(custom))
		for _, r := range custom {
			byID[r.ID] = true
		}
		merged := make([]Rule, 0, len(custom)+len(rs.Rules))
		merged = append(merged, custom...)
		for _, r := range rs.Rules {
			if !byID[r.ID] {
				merged = append(merged, r)
			}
		}
		rs.Rules = merged
		rs.Version += "+custom"
	}
	return rs, rs.compile()
}

func (rs *RuleSet) compile() error {
	rs.compiled = make([]compiledRule, 0, len(rs.Rules))
	for _, r := range rs.Rules {
		cr := compiledRule{rule: r}
		var err error
		if r.Match.UARegex != "" {
			cr.uaRe, err = regexp.Compile("(?i)" + r.Match.UARegex)
			if err != nil {
				return fmt.Errorf("rule %s ua_regex: %w", r.ID, err)
			}
		}
		if r.Match.RefererRegex != "" {
			cr.refererRe, err = regexp.Compile("(?i)" + r.Match.RefererRegex)
			if err != nil {
				return fmt.Errorf("rule %s referer_regex: %w", r.ID, err)
			}
		}
		if r.Match.PathRegex != "" {
			cr.pathRe, err = regexp.Compile("(?i)" + r.Match.PathRegex)
			if err != nil {
				return fmt.Errorf("rule %s path_regex: %w", r.ID, err)
			}
		}
		for _, s := range r.Match.UAContains {
			cr.uaContains = append(cr.uaContains, strings.ToLower(s))
		}
		for _, s := range r.Match.RefererContains {
			cr.refererContains = append(cr.refererContains, strings.ToLower(s))
		}
		cr.refererParam = r.Match.RefererParam
		rs.compiled = append(rs.compiled, cr)
	}
	return nil
}

// Classify matches a request against the ruleset. params are allowlisted
// referer query parameters, used for signals such as Doubao's XBridge marker.
func (rs *RuleSet) Classify(ua, referer, path string, params map[string]string) model.Classification {
	lowerUA := strings.ToLower(ua)
	lowerRef := strings.ToLower(referer)
	for _, c := range rs.compiled {
		if !c.matches(lowerUA, lowerRef, path, params) {
			continue
		}
		return model.Classification{
			Kind:         c.rule.Kind,
			Vendor:       c.rule.Vendor,
			Product:      c.rule.Product,
			RuleID:       c.rule.ID,
			VerifyIPList: c.rule.Verify.IPList,
			VerifyRDNS:   c.rule.Verify.RDNS,
		}
	}
	if strings.TrimSpace(ua) == "" {
		return model.Classification{Kind: model.KindUnknown, Product: "Empty UA"}
	}
	if webviewRe.MatchString(ua) {
		return model.Classification{Kind: model.KindOtherInApp, Product: "Unknown WebView"}
	}
	if genericBotRe.MatchString(ua) {
		return model.Classification{Kind: model.KindOtherBot, Product: "Unknown bot"}
	}
	return model.Classification{Kind: model.KindHuman}
}

func (c compiledRule) matches(lowerUA, lowerRef, path string, params map[string]string) bool {
	if c.uaRe != nil && !c.uaRe.MatchString(lowerUA) {
		return false
	}
	for _, s := range c.uaContains {
		if !strings.Contains(lowerUA, s) {
			return false
		}
	}
	if c.refererRe != nil && !c.refererRe.MatchString(lowerRef) {
		return false
	}
	for _, s := range c.refererContains {
		if !strings.Contains(lowerRef, s) {
			return false
		}
	}
	if c.refererParam != "" {
		if _, ok := params[c.refererParam]; !ok {
			return false
		}
	}
	if c.pathRe != nil && !c.pathRe.MatchString(path) {
		return false
	}
	return true
}

// Rules returns the active rules, useful for docs and the rules page.
func (rs *RuleSet) RulesList() []Rule { return rs.Rules }
