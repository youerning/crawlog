package classify

import (
	"regexp"
	"strings"
)

var builtinNoiseUAs = []string{
	"Gatus/",
	"kube-probe",
	"GoogleHC/",
	"ELB-HealthChecker",
	"UptimeRobot",
	"Pingdom",
	"StatusCake",
	"Better Uptime",
}

var builtinNoisePaths = []string{
	"/healthz",
	"/health",
	"/readyz",
	"/livez",
	"/metrics",
	"/ping",
	"/-/health",
}

// NoiseMatcher identifies monitoring and health-check traffic. Noise is a
// flag, not a client kind: a GPTBot request to /healthz is still GPTBot.
type NoiseMatcher struct {
	uas   []string
	paths []string
}

func NewNoiseMatcher(extraUAs, extraPaths []string) *NoiseMatcher {
	n := &NoiseMatcher{
		uas:   append([]string{}, builtinNoiseUAs...),
		paths: append([]string{}, builtinNoisePaths...),
	}
	for _, u := range extraUAs {
		if u != "" {
			n.uas = append(n.uas, u)
		}
	}
	for _, p := range extraPaths {
		if p != "" {
			n.paths = append(n.paths, p)
		}
	}
	return n
}

func (n *NoiseMatcher) Match(ua, path string) bool {
	lower := strings.ToLower(ua)
	for _, u := range n.uas {
		if strings.Contains(lower, strings.ToLower(u)) {
			return true
		}
	}
	clean := path
	if i := strings.IndexByte(clean, '?'); i >= 0 {
		clean = clean[:i]
	}
	for _, p := range n.paths {
		if clean == p || strings.HasPrefix(clean, p+"/") {
			return true
		}
	}
	return false
}

var assetRe = regexp.MustCompile(`(?i)\.(css|js|mjs|map|png|jpe?g|gif|svg|ico|webp|avif|bmp|tiff?|woff2?|ttf|otf|eot|mp4|webm|ogg|mp3|wav|flac|wasm|webmanifest|json|xml)$`)

// IsAssetPath reports whether a path is a static asset rather than content.
func IsAssetPath(path string) bool {
	clean := path
	if i := strings.IndexByte(clean, '?'); i >= 0 {
		clean = clean[:i]
	}
	return assetRe.MatchString(clean)
}

// IsPageview applies the Hit -> Pageview rule.
func IsPageview(method string, status int, noise, asset bool, path string) bool {
	if noise || asset {
		return false
	}
	if method != "GET" && method != "HEAD" {
		return false
	}
	if status < 200 || status >= 400 {
		return false
	}
	return !isUtilityPath(path)
}

func isUtilityPath(path string) bool {
	clean := path
	if i := strings.IndexByte(clean, '?'); i >= 0 {
		clean = clean[:i]
	}
	for _, p := range []string{"/api/", "/v1/", "/graphql", "/mcp", "/_nuxt/", "/_next/", "/static/"} {
		if strings.HasPrefix(clean, p) {
			return true
		}
	}
	return false
}
