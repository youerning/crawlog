package logparse

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

var defaultW3CFields = []string{
	"date", "time", "s-ip", "cs-method", "cs-uri-stem", "cs-uri-query",
	"s-port", "cs-username", "c-ip", "cs(User-Agent)", "cs(Referer)",
	"sc-status", "sc-substatus", "sc-win32-status", "time-taken",
}

func parseW3C(s string, fields []string, loc *time.Location) (*model.RawHit, error) {
	if len(fields) == 0 {
		fields = defaultW3CFields
	}
	values := strings.Fields(s)
	if len(values) < len(fields) {
		return nil, fmt.Errorf("W3C field count mismatch: header %d, line %d", len(fields), len(values))
	}
	m := make(map[string]string, len(fields))
	for i, f := range fields {
		m[strings.ToLower(f)] = values[i]
	}
	get := func(names ...string) string {
		for _, n := range names {
			if v, ok := m[strings.ToLower(n)]; ok && v != "-" {
				return v
			}
		}
		return ""
	}

	date, tm := get("date"), get("time")
	if date == "" || tm == "" {
		return nil, fmt.Errorf("W3C line missing date/time")
	}
	ts, err := time.ParseInLocation("2006-01-02 15:04:05", date+" "+tm, loc)
	if err != nil {
		return nil, fmt.Errorf("parse W3C time %q %q: %w", date, tm, err)
	}
	path := get("cs-uri-stem")
	path = addQuery(path, get("cs-uri-query"))
	ua := decodeW3C(get("cs(User-Agent)", "cs-user-agent"))
	ref := decodeW3C(get("cs(Referer)", "cs-referer"))
	host := stripPort(get("cs-host", "cs(Host)"))
	port := get("s-port")
	scheme := ""
	if port == "443" {
		scheme = "https"
	} else if port == "80" {
		scheme = "http"
	}
	hit := rawHit(ts, get("c-ip"), host, get("cs-method"), path,
		get("cs-version", "cs-protocol"), ua, ref,
		parseInt(get("sc-status")), parseSize(get("sc-bytes", "cs-bytes")),
		durationFromMs(get("time-taken")))
	hit.Scheme = scheme
	return hit, nil
}

func decodeW3C(s string) string {
	if s == "" {
		return ""
	}
	if v, err := url.QueryUnescape(s); err == nil {
		return v
	}
	return s
}
