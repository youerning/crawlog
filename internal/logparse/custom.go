package logparse

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

type customParser struct {
	re   *regexp.Regexp
	opts Options
	loc  *time.Location
	xff  bool
}

func compileCustom(opts Options, loc *time.Location) (*customParser, error) {
	format := strings.ReplaceAll(opts.Format, "\\t", "\t")
	var (
		b      strings.Builder
		groups = map[string]bool{}
		xf     bool
	)
	b.WriteString("^")
	add := func(name, pattern string) {
		n := name
		for i := 2; groups[n]; i++ {
			n = fmt.Sprintf("%s%d", name, i)
		}
		groups[n] = true
		b.WriteString("(?P<" + n + ">" + pattern + ")")
	}
	hasDate, hasTime, hasDatetime := false, false, false

	for i := 0; i < len(format); i++ {
		ch := format[i]
		if ch == '~' && i+2 < len(format) && format[i+1] == 'h' && format[i+2] == '{' {
			// GoAccess XFF syntax: ~h{, } — the braces hold the list delimiters.
			j := strings.IndexByte(format[i+3:], '}')
			if j < 0 {
				return nil, fmt.Errorf("unterminated XFF specifier")
			}
			i += 3 + j
			add("host", `[^"\]]+`)
			xf = true
			continue
		}
		if ch != '%' {
			switch ch {
			case '\t':
				b.WriteString(`\t+`)
			case ' ':
				b.WriteString(`\s+`)
			default:
				b.WriteString(regexp.QuoteMeta(string(ch)))
			}
			continue
		}
		if i+1 >= len(format) {
			return nil, fmt.Errorf("custom format ends with %%")
		}
		i++
		spec := format[i]
		switch spec {
		case '%':
			b.WriteString("%")
		case '^':
			b.WriteString(`(?:.*?)`)
		case '~':
			if i+1 < len(format) && format[i+1] == 'h' {
				// ~h{", "} — X-Forwarded-For host list
				if i+2 >= len(format) || format[i+2] != '{' {
					return nil, fmt.Errorf("XFF specifier must look like ~h{, }")
				}
				j := strings.IndexByte(format[i+3:], '}')
				if j < 0 {
					return nil, fmt.Errorf("unterminated XFF specifier")
				}
				i += 3 + j
				add("host", `[^"\]]+`)
				xf = true
			} else {
				b.WriteString(`\s*`)
			}
		case 'h':
			add("host", `\S+`)
		case 'd':
			hasDate = true
			if opts.DateFormat == "" {
				add("date", `[^\s\]]+`)
			} else {
				re, err := strftimeRegex(opts.DateFormat)
				if err != nil {
					return nil, err
				}
				add("date", re)
			}
		case 't':
			hasTime = true
			if opts.TimeFormat == "" {
				add("time", `[^\s\]]+`)
			} else {
				re, err := strftimeRegex(opts.TimeFormat)
				if err != nil {
					return nil, err
				}
				add("time", re)
			}
		case 'x':
			hasDatetime = true
			if opts.DatetimeFormat == "" {
				add("datetime", `[^\s\]]+`)
			} else {
				re, err := strftimeRegex(opts.DatetimeFormat)
				if err != nil {
					return nil, err
				}
				add("datetime", re)
			}
		case 'r':
			add("request", `.+?`)
		case 'm':
			add("method", `\S+`)
		case 'U':
			add("path", `\S+`)
		case 'q':
			add("query", `\S*`)
		case 'H':
			add("protocol", `\S+`)
		case 's':
			add("status", `\d{3}`)
		case 'b':
			add("bytes", `\d+|-`)
		case 'R':
			add("referer", `.*?`)
		case 'u':
			add("ua", `.*?`)
		case 'v':
			add("vhost", `\S+`)
		case 'e':
			b.WriteString(`(?:\S+)`)
		case 'C':
			b.WriteString(`(?:\S+)`)
		case 'D':
			add("duration_us", `\d+`)
		case 'T':
			add("duration_s", `[\d.]+`)
		case 'L':
			add("duration_ms", `[\d.]+`)
		case 'n':
			add("duration_ns", `\d+`)
		case 'K', 'k', 'M':
			b.WriteString(`(?:[^\s"]*)`)
		default:
			return nil, fmt.Errorf("unsupported custom format specifier %%%c", spec)
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, fmt.Errorf("compile custom format: %w", err)
	}
	if hasDate && opts.DateFormat == "" {
		return nil, fmt.Errorf("custom format uses %%d but date_format is empty")
	}
	if hasTime && opts.TimeFormat == "" {
		return nil, fmt.Errorf("custom format uses %%t but time_format is empty")
	}
	_ = hasDatetime
	return &customParser{re: re, opts: opts, loc: loc, xff: xf}, nil
}

func (c *customParser) parse(s string) (*model.RawHit, error) {
	m := c.re.FindStringSubmatch(s)
	if m == nil {
		return nil, fmt.Errorf("line does not match custom format")
	}
	vals := map[string]string{}
	for i, name := range c.re.SubexpNames() {
		if name != "" && i < len(m) {
			vals[name] = m[i]
		}
	}
	get := func(names ...string) string {
		for _, n := range names {
			if v, ok := vals[n]; ok && v != "" {
				return v
			}
		}
		return ""
	}

	ip := get("host")
	if c.xff {
		ip = firstIP(ip)
	}
	host := stripPort(get("vhost"))
	request := get("request")
	method, path, proto, urlHost, scheme := parseRequestLine(request)
	if v := get("method"); v != "" {
		method = v
	}
	if v := get("path"); v != "" {
		path = v
	}
	if v := get("protocol"); v != "" {
		proto = v
	}
	path = addQuery(path, get("query"))
	if host == "" {
		host = urlHost
	}
	if path == "" {
		path = "-"
	}
	ts, err := parseCustomTime(get("date"), get("time"), get("datetime"), c.opts, c.loc)
	if err != nil {
		return nil, err
	}
	dur := time.Duration(0)
	switch {
	case get("duration_ns") != "":
		dur = time.Duration(parseFloat(get("duration_ns")))
	case get("duration_us") != "":
		dur = durationFromMicros(get("duration_us"))
	case get("duration_ms") != "":
		dur = durationFromMs(get("duration_ms"))
	case get("duration_s") != "":
		dur = durationFromSeconds(get("duration_s"))
	}
	hit := rawHit(ts, ip, host, method, path, proto, dash(get("ua")), dash(get("referer")),
		parseInt(get("status")), parseSize(get("bytes")), dur)
	hit.Scheme = schemeFromRequest(scheme, path)
	return hit, nil
}

func firstIP(s string) string {
	for _, f := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == ';' || r == '|' || r == '"'
	}) {
		if v := strings.TrimSpace(f); net.ParseIP(v) != nil {
			return v
		}
	}
	return strings.TrimSpace(s)
}
