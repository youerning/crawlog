package logparse

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/youerning/crawlog/internal/model"
)

// ErrSkip is returned for comment/header lines that carry no request.
var ErrSkip = errors.New("skip line")

const (
	FormatAuto          = "auto"
	FormatTraefikJSON   = "traefik"
	FormatTraefikCLF    = "traefikclf"
	FormatCombined      = "combined"
	FormatVCombined     = "vcombined"
	FormatVCombinedPort = "vcombined_port"
	FormatCommon        = "common"
	FormatVCommon       = "vcommon"
	FormatVCommonPort   = "vcommon_port"
	FormatW3C           = "w3c"
	FormatCloudFront    = "cloudfront"
	FormatCloudStorage  = "cloudstorage"
	FormatAWSElb        = "awselb"
	FormatAWSAlb        = "awsalb"
	FormatAWSS3         = "awss3"
	FormatSquid         = "squid"
	FormatCaddy         = "caddy"
	FormatCustom        = "custom"
)

// Options controls log parsing. Format may be a GoAccess predefined name, an
// alias, "auto", or a custom format string containing '%' specifiers.
type Options struct {
	Format         string
	DateFormat     string
	TimeFormat     string
	DatetimeFormat string
	Timezone       string
}

// Reader is stateful because W3C and CloudFront logs carry a #Fields: header
// that defines the column order for the following lines.
type Reader struct {
	opts     Options
	format   string
	explicit bool
	loc      *time.Location

	fields  []string
	sep     byte // ' ' for W3C, '\t' for CloudFront
	haveHdr bool

	csvHeader []string
	custom    *customParser
}

func NewReader(opts Options) (*Reader, error) {
	if opts.Timezone == "" {
		opts.Timezone = "UTC"
	}
	r := &Reader{opts: opts}
	loc, err := time.LoadLocation(opts.Timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid log timezone %q: %w", opts.Timezone, err)
	}
	r.loc = loc
	r.format = normalizeFormat(opts.Format)
	if r.format == "" {
		r.format = FormatAuto
	}
	if r.format != FormatAuto {
		r.explicit = true
	}
	if r.format == FormatCustom {
		r.custom, err = compileCustom(opts, r.loc)
		if err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Format returns the currently selected format.
func (r *Reader) Format() string { return r.format }

// Parse parses one line. Header/comment lines return ErrSkip.
func (r *Reader) Parse(line []byte, file string, lineNo int) (*model.RawHit, error) {
	s := strings.TrimSpace(stripBOM(string(line)))
	if s == "" {
		return nil, ErrSkip
	}
	if strings.HasPrefix(s, "#") {
		if err := r.readHeader(s); err != nil {
			return nil, err
		}
		return nil, ErrSkip
	}
	if r.format == FormatAuto {
		f, err := detectFormat(s)
		if err != nil {
			return nil, err
		}
		r.format = f
		if f == FormatCustom {
			r.custom, err = compileCustom(r.opts, r.loc)
			if err != nil {
				return nil, err
			}
		}
	}

	var (
		hit *model.RawHit
		err error
	)
	switch r.format {
	case FormatTraefikJSON:
		hit, err = parseTraefikJSON(s)
	case FormatCaddy:
		hit, err = parseCaddy(s, r.loc)
	case FormatCombined, FormatVCombined, FormatVCombinedPort, FormatCommon, FormatVCommon, FormatVCommonPort:
		hit, err = parseCLF(s, r.format)
	case FormatTraefikCLF:
		hit, err = parseTraefikCLF(s)
	case FormatW3C:
		hit, err = parseW3C(s, r.fields, r.loc)
	case FormatCloudFront:
		hit, err = parseCloudFront(s, r.fields, r.sep, r.loc)
	case FormatCloudStorage:
		hit, err = r.parseCloudStorage(s)
	case FormatAWSElb:
		hit, err = parseAWSElb(s)
	case FormatAWSAlb:
		hit, err = parseAWSAlb(s)
	case FormatAWSS3:
		hit, err = parseAWSS3(s)
	case FormatSquid:
		hit, err = parseSquid(s)
	case FormatCustom:
		if r.custom == nil {
			r.custom, err = compileCustom(r.opts, r.loc)
			if err != nil {
				return nil, err
			}
		}
		hit, err = r.custom.parse(s)
	default:
		err = fmt.Errorf("unsupported log format %q", r.format)
	}
	if err != nil {
		return nil, err
	}
	if hit != nil {
		hit.File = file
		hit.Line = lineNo
	}
	return hit, nil
}

func (r *Reader) readHeader(line string) error {
	lower := strings.ToLower(line)
	if !strings.HasPrefix(lower, "#fields:") {
		return nil
	}
	rest := strings.TrimSpace(line[len("#Fields:"):])
	if rest == "" {
		rest = strings.TrimSpace(line[len("#fields:"):])
	}
	sep := byte(' ')
	if strings.Contains(rest, "\t") {
		sep = '\t'
		r.fields = splitAny(rest, '\t')
	} else {
		r.fields = strings.Fields(rest)
	}
	for i := range r.fields {
		r.fields[i] = strings.TrimSpace(r.fields[i])
	}
	r.sep = sep
	r.haveHdr = true
	if r.format == FormatAuto {
		if fieldsAreCloudFront(r.fields) {
			r.format = FormatCloudFront
		} else {
			r.format = FormatW3C
		}
	}
	return nil
}

func fieldsAreCloudFront(fields []string) bool {
	for _, f := range fields {
		l := strings.ToLower(f)
		if l == "x-edge-location" || l == "x-edge-request-id" || l == "x-forwarded-for" {
			return true
		}
	}
	return false
}

func normalizeFormat(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return FormatAuto
	}
	if strings.Contains(s, "%") {
		return FormatCustom
	}
	key := strings.ToUpper(strings.ReplaceAll(s, "-", "_"))
	switch key {
	case "AUTO":
		return FormatAuto
	case "TRAEFIK", "TRAEFIK_JSON", "TRAEFIKJSON":
		return FormatTraefikJSON
	case "TRAEFIKCLF", "TRAEFIK_CLF":
		return FormatTraefikCLF
	case "COMBINED", "NCSA", "NGINX", "APACHE", "CLF":
		return FormatCombined
	case "VCOMBINED":
		return FormatVCombined
	case "VCOMBINED_PORT":
		return FormatVCombinedPort
	case "COMMON":
		return FormatCommon
	case "VCOMMON":
		return FormatVCommon
	case "VCOMMON_PORT":
		return FormatVCommonPort
	case "W3C", "IIS":
		return FormatW3C
	case "CLOUDFRONT", "CLOUDFRONT_STANDARD":
		return FormatCloudFront
	case "CLOUDSTORAGE", "GCS", "GOOGLE_CLOUD_STORAGE":
		return FormatCloudStorage
	case "AWSELB", "ELB":
		return FormatAWSElb
	case "AWSALB", "ALB":
		return FormatAWSAlb
	case "AWSS3", "S3":
		return FormatAWSS3
	case "SQUID":
		return FormatSquid
	case "CADDY", "CADDY_JSON":
		return FormatCaddy
	default:
		// Preserve unknown names as-is so the error message is useful.
		return strings.ToLower(s)
	}
}

func detectFormat(s string) (string, error) {
	if strings.HasPrefix(s, "{") {
		return detectJSON(s)
	}
	if strings.Contains(s, "REST.") && strings.Contains(s, "[") {
		return FormatAWSS3, nil
	}
	if squidResultRe.MatchString(s) {
		return FormatSquid, nil
	}
	if strings.Count(s, "\t") >= 5 && !strings.HasPrefix(s, "#") {
		return FormatCloudFront, nil
	}
	if strings.Count(s, ",") >= 6 && strings.HasPrefix(strings.TrimSpace(s), `"`) {
		return FormatCloudStorage, nil
	}
	if strings.Contains(s, "elb") || strings.HasPrefix(s, "http ") || strings.HasPrefix(s, "https ") {
		if looksLikeALB(s) {
			return FormatAWSAlb, nil
		}
		if looksLikeELB(s) {
			return FormatAWSElb, nil
		}
	}
	tokens, err := splitFields(s)
	if err != nil {
		return "", fmt.Errorf("unrecognized log format: %w", err)
	}
	if len(tokens) >= 7 {
		if isIP(tokens[0]) && looksCLFDate(tokens[3]) {
			if len(tokens) >= 13 && strings.HasSuffix(tokens[len(tokens)-1], "ms") {
				return FormatTraefikCLF, nil
			}
			if len(tokens) >= 9 && (tokens[7] != "-" || tokens[8] != "-") {
				return FormatCombined, nil
			}
			return FormatCommon, nil
		}
		if isIP(tokens[1]) && looksCLFDate(tokens[4]) {
			if len(tokens) >= 10 && (tokens[8] != "-" || tokens[9] != "-") {
				return FormatVCombined, nil
			}
			return FormatVCommon, nil
		}
		if looksISO(tokens[0]) && len(tokens) >= 12 && strings.Contains(tokens[2], ":") {
			return FormatAWSElb, nil
		}
		if looksISO(tokens[1]) && isALBType(tokens[0]) {
			return FormatAWSAlb, nil
		}
		if looksSquidTimestamp(tokens[0]) && isInt(tokens[1]) && strings.Contains(tokens[3], "/") {
			return FormatSquid, nil
		}
		if len(tokens) >= 12 && strings.HasSuffix(tokens[len(tokens)-1], "ms") {
			return FormatTraefikCLF, nil
		}
	}
	return "", fmt.Errorf("unrecognized log format; use -format with a GoAccess format name or a custom %% format")
}

func detectJSON(s string) (string, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return "", fmt.Errorf("invalid JSON log line: %w", err)
	}
	if _, ok := m["ClientHost"]; ok {
		return FormatTraefikJSON, nil
	}
	if _, ok := m["StartUTC"]; ok {
		return FormatTraefikJSON, nil
	}
	if _, ok := m["request"]; ok {
		if _, ok := m["status"]; ok {
			return FormatCaddy, nil
		}
		if _, ok := m["duration"]; ok {
			return FormatCaddy, nil
		}
	}
	return "", fmt.Errorf("JSON log line is not Traefik or Caddy format; use -format")
}

var (
	squidResultRe = regexp.MustCompile(`\bTCP_(MISS|HIT|DENIED|TUNNEL|REFRESH|STALE|MEM|NEGATIVE_HIT|SWAP|CLIENT_ABORTED)/\d{3}\b`)
	albTypeRe     = regexp.MustCompile(`^(http|https|h2|grpcs|ws|wss)$`)
)

func isALBType(s string) bool { return albTypeRe.MatchString(s) }

func looksLikeALB(s string) bool {
	t, err := splitFields(s)
	return err == nil && len(t) > 2 && isALBType(t[0]) && looksISO(t[1])
}

func looksLikeELB(s string) bool {
	t, err := splitFields(s)
	return err == nil && len(t) >= 12 && looksISO(t[0]) && strings.Contains(t[2], ":")
}

// splitFields tokenizes space-separated logs while keeping quoted strings and
// bracketed timestamps as single fields. Backslash escapes inside quotes are
// honored (Apache/Nginx escape quotes as \").
func splitFields(line string) ([]string, error) {
	var (
		out       []string
		b         strings.Builder
		inQuote   bool
		inBracket bool
		escaped   bool
	)
	flush := func(force bool) {
		if force || b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	for _, r := range line {
		switch {
		case escaped:
			b.WriteRune(r)
			escaped = false
		case r == '\\' && inQuote:
			escaped = true
		case r == '"' && !inBracket:
			if inQuote {
				inQuote = false
				flush(true)
			} else {
				flush(false)
				inQuote = true
			}
		case r == '[' && !inQuote:
			flush(false)
			inBracket = true
		case r == ']' && inBracket:
			inBracket = false
			flush(true)
		case unicode.IsSpace(r) && !inQuote && !inBracket:
			flush(false)
		default:
			b.WriteRune(r)
		}
	}
	if inQuote || inBracket {
		return nil, fmt.Errorf("unbalanced quotes/brackets")
	}
	flush(false)
	return out, nil
}

func splitAny(s string, sep byte) []string {
	parts := strings.Split(s, string(sep))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func stripBOM(s string) string {
	return strings.TrimPrefix(s, "\ufeff")
}

// parseRequestLine splits "GET /path HTTP/1.1" and expands absolute URLs.
func parseRequestLine(req string) (method, path, protocol, host, scheme string) {
	req = strings.TrimSpace(req)
	if req == "" || req == "-" {
		return "", "", "", "", ""
	}
	first := strings.IndexByte(req, ' ')
	last := strings.LastIndexByte(req, ' ')
	if first <= 0 {
		return "", req, "", "", ""
	}
	method = req[:first]
	if last <= first {
		path = strings.TrimSpace(req[first+1:])
	} else {
		path = strings.TrimSpace(req[first+1 : last])
		protocol = strings.TrimSpace(req[last+1:])
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		if u, err := url.Parse(path); err == nil {
			host = strings.ToLower(u.Hostname())
			scheme = strings.ToLower(u.Scheme)
			path = u.EscapedPath()
			if path == "" {
				path = "/"
			}
			if u.RawQuery != "" {
				path += "?" + u.RawQuery
			}
		}
	}
	return method, path, protocol, host, scheme
}

func addQuery(path, query string) string {
	if query == "" || query == "-" {
		return path
	}
	if path == "" {
		path = "/"
	}
	if strings.Contains(path, "?") {
		return path + "&" + query
	}
	return path + "?" + query
}

func parseSize(s string) int64 {
	if s == "" || s == "-" {
		return 0
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

func parseInt(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func isIP(s string) bool { return net.ParseIP(strings.TrimSpace(s)) != nil }

func isInt(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func looksISO(s string) bool {
	if len(s) < 10 {
		return false
	}
	_, err := time.Parse(time.RFC3339Nano, s)
	if err == nil {
		return true
	}
	_, err = time.Parse("2006-01-02T15:04:05.999999Z07:00", s)
	return err == nil
}

func looksCLFDate(s string) bool {
	if len(s) < 20 {
		return false
	}
	_, err := time.Parse("02/Jan/2006:15:04:05 -0700", s)
	return err == nil
}

func looksSquidTimestamp(s string) bool {
	if !strings.Contains(s, ".") {
		return false
	}
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func stripPort(hostport string) string {
	if hostport == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	if strings.HasPrefix(hostport, "[") {
		if i := strings.IndexByte(hostport, ']'); i > 0 {
			return hostport[1:i]
		}
	}
	// Bare IPv4:port, but do not break bare IPv6.
	if strings.Count(hostport, ":") == 1 {
		if i := strings.LastIndexByte(hostport, ':'); i > 0 {
			if net.ParseIP(hostport[:i]) != nil {
				return hostport[:i]
			}
		}
	}
	return hostport
}

func durationFromMs(s string) time.Duration {
	return time.Duration(parseFloat(s) * float64(time.Millisecond))
}

func durationFromSeconds(s string) time.Duration {
	return time.Duration(parseFloat(s) * float64(time.Second))
}

func durationFromMicros(s string) time.Duration {
	return time.Duration(parseFloat(s) * float64(time.Microsecond))
}

func schemeFromRequest(scheme, path string) string {
	if scheme != "" {
		return scheme
	}
	if strings.HasPrefix(path, "https://") {
		return "https"
	}
	if strings.HasPrefix(path, "http://") {
		return "http"
	}
	return ""
}

func rawHit(ts time.Time, ip, host, method, path, proto, ua, ref string, status int, size int64, dur time.Duration) *model.RawHit {
	return &model.RawHit{
		TS:       ts.UTC(),
		IP:       ip,
		Host:     host,
		Method:   strings.ToUpper(method),
		Path:     path,
		Protocol: proto,
		UA:       ua,
		Referer:  ref,
		Status:   status,
		Bytes:    size,
		Duration: dur,
	}
}
