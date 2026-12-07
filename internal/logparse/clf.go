package logparse

import (
	"fmt"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

func parseCLF(s, format string) (*model.RawHit, error) {
	tokens, err := splitFields(s)
	if err != nil {
		return nil, err
	}
	vhost := ""
	idx := 0
	switch format {
	case FormatVCombined, FormatVCombinedPort, FormatVCommon, FormatVCommonPort:
		if len(tokens) < 8 {
			return nil, fmt.Errorf("short vhost CLF line: %d fields", len(tokens))
		}
		vhost = stripPort(tokens[0])
		idx = 1
	}
	if len(tokens) < idx+7 {
		return nil, fmt.Errorf("short CLF line: %d fields", len(tokens))
	}
	ip := tokens[idx]
	date := tokens[idx+3]
	request := tokens[idx+4]
	status := parseInt(tokens[idx+5])
	size := parseSize(tokens[idx+6])
	ref, ua := "", ""
	if len(tokens) >= idx+9 {
		ref = dash(tokens[idx+7])
		ua = dash(tokens[idx+8])
	}
	ts, err := time.Parse("02/Jan/2006:15:04:05 -0700", date)
	if err != nil {
		return nil, fmt.Errorf("parse CLF date %q: %w", date, err)
	}
	method, path, proto, host, scheme := parseRequestLine(request)
	if vhost != "" {
		host = vhost
	}
	if path == "" {
		path = "-"
	}
	hit := rawHit(ts, ip, host, method, path, proto, ua, ref, status, size, 0)
	hit.Scheme = schemeFromRequest(scheme, path)
	return hit, nil
}

func parseTraefikCLF(s string) (*model.RawHit, error) {
	tokens, err := splitFields(s)
	if err != nil {
		return nil, err
	}
	if len(tokens) < 13 {
		return nil, fmt.Errorf("short Traefik CLF line: %d fields", len(tokens))
	}
	ts, err := time.Parse("02/Jan/2006:15:04:05 -0700", tokens[3])
	if err != nil {
		return nil, fmt.Errorf("parse Traefik CLF date %q: %w", tokens[3], err)
	}
	method, path, proto, urlHost, scheme := parseRequestLine(tokens[4])
	if p := dash(tokens[11]); p != "-" {
		path = p
	}
	host := stripPort(dash(tokens[10]))
	if host == "-" || host == "" {
		host = urlHost
	}
	dur := strings.TrimSuffix(strings.TrimSpace(tokens[12]), "ms")
	hit := rawHit(ts, tokens[0], host, method, path, proto, dash(tokens[8]), dash(tokens[7]),
		parseInt(tokens[5]), parseSize(tokens[6]), durationFromMs(dur))
	hit.Scheme = schemeFromRequest(scheme, path)
	return hit, nil
}

func dash(s string) string {
	if s == "-" {
		return ""
	}
	return s
}
