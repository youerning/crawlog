package logparse

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

var defaultCloudFrontFields = []string{
	"date", "time", "x-edge-location", "sc-bytes", "c-ip", "cs-method",
	"cs(Host)", "cs-uri-stem", "sc-status", "cs(Referer)", "cs(User-Agent)",
	"cs-uri-query", "cs(Cookie)", "x-edge-result-type", "x-edge-request-id",
	"x-host-header", "cs-protocol", "cs-bytes", "time-taken", "x-forwarded-for",
	"ssl-protocol", "ssl-cipher", "x-edge-response-result-type",
	"cs-protocol-version", "fle-status", "fle-encrypted-fields",
}

func parseCloudFront(s string, fields []string, sep byte, loc *time.Location) (*model.RawHit, error) {
	if len(fields) == 0 {
		fields = defaultCloudFrontFields
	}
	if sep == 0 {
		if strings.Contains(s, "\t") {
			sep = '\t'
		} else {
			sep = ' '
		}
	}
	var values []string
	if sep == '\t' {
		values = strings.Split(s, "\t")
	} else {
		values = strings.Fields(s)
	}
	if len(values) < len(fields) {
		return nil, fmt.Errorf("CloudFront field count mismatch: header %d, line %d", len(fields), len(values))
	}
	m := make(map[string]string, len(fields))
	for i, f := range fields {
		m[strings.ToLower(strings.TrimSpace(f))] = strings.TrimSpace(values[i])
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
		return nil, fmt.Errorf("CloudFront line missing date/time")
	}
	ts, err := time.ParseInLocation("2006-01-02 15:04:05", date+" "+tm, loc)
	if err != nil {
		return nil, fmt.Errorf("parse CloudFront time %q %q: %w", date, tm, err)
	}
	path := get("cs-uri-stem")
	path = addQuery(path, get("cs-uri-query"))
	ua := decodeCloudFront(get("cs(User-Agent)", "cs-user-agent"))
	ref := decodeCloudFront(get("cs(Referer)", "cs-referer"))
	proto := get("cs-protocol", "cs-protocol-version")
	scheme := ""
	if proto == "http" || proto == "https" {
		scheme = proto
	}
	hit := rawHit(ts, get("c-ip"), stripPort(get("cs(Host)", "cs-host", "x-host-header")),
		get("cs-method"), path, proto, ua, ref,
		parseInt(get("sc-status")), parseSize(get("sc-bytes")),
		durationFromSeconds(get("time-taken")))
	hit.Scheme = scheme
	return hit, nil
}

func decodeCloudFront(s string) string {
	if s == "" {
		return ""
	}
	if v, err := url.QueryUnescape(s); err == nil {
		return v
	}
	return s
}
