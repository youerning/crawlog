package logparse

import (
	"encoding/csv"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

// parseCloudStorage handles Google Cloud Storage access logs in CSV form. The
// fixed column layout follows GoAccess; a header row, when present, overrides
// the positions by name.
func (r *Reader) parseCloudStorage(s string) (*model.RawHit, error) {
	cr := csv.NewReader(strings.NewReader(s))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	rec, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("parse CloudStorage CSV: %w", err)
	}
	if isCSVHeader(rec) {
		r.csvHeader = make([]string, len(rec))
		for i, v := range rec {
			r.csvHeader[i] = strings.ToLower(strings.TrimSpace(v))
		}
		return nil, ErrSkip
	}

	get := func(names ...string) string {
		if len(r.csvHeader) > 0 {
			for _, n := range names {
				for i, h := range r.csvHeader {
					if h == n && i < len(rec) {
						return rec[i]
					}
				}
			}
		}
		return ""
	}
	fixed := func(i int) string {
		if i < len(rec) {
			return rec[i]
		}
		return ""
	}

	timeStr := get("time_micros", "time", "timestamp", "datetime", "start_time")
	if timeStr == "" {
		timeStr = fixed(0)
	}
	ip := get("c_ip", "c-ip", "ip", "remote_ip")
	if ip == "" {
		ip = fixed(1)
	}
	method := get("cs_method", "method")
	if method == "" {
		method = fixed(4)
	}
	uri := get("cs_uri", "uri", "request_uri", "url")
	if uri == "" {
		uri = fixed(5)
	}
	status := get("sc_status", "status")
	if status == "" {
		status = fixed(6)
	}
	size := get("sc_bytes", "bytes", "sc_bytes_sent", "bytes_sent")
	if size == "" {
		size = fixed(8)
	}
	latency := get("time_taken", "latency", "time_taken_micros", "duration")
	if latency == "" {
		latency = fixed(9)
	}
	ref := get("cs_referer", "referer", "referrer")
	if ref == "" {
		ref = fixed(11)
	}
	ua := get("cs_user_agent", "user_agent", "ua")
	if ua == "" {
		ua = fixed(12)
	}

	ts, err := parseCloudStorageTime(timeStr, r.loc)
	if err != nil {
		return nil, err
	}
	host := ""
	path := uri
	if strings.HasPrefix(uri, "http://") || strings.HasPrefix(uri, "https://") {
		if u, err := url.Parse(uri); err == nil {
			host = u.Hostname()
			path = u.EscapedPath()
			if u.RawQuery != "" {
				path += "?" + u.RawQuery
			}
		}
	}
	hit := rawHit(ts, ip, host, method, path, "", dash(ua), dash(ref),
		parseInt(status), parseSize(size), durationFromMicros(latency))
	if strings.HasPrefix(uri, "https://") {
		hit.Scheme = "https"
	} else if strings.HasPrefix(uri, "http://") {
		hit.Scheme = "http"
	}
	return hit, nil
}

func parseCloudStorageTime(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return time.Time{}, fmt.Errorf("CloudStorage line missing time")
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		switch {
		case n > 1_000_000_000_000_000_000: // nanoseconds
			return time.Unix(0, n).UTC(), nil
		case n > 1_000_000_000_000_000: // microseconds
			return time.Unix(0, n*1000).UTC(), nil
		case n > 1_000_000_000_000: // milliseconds
			return time.Unix(0, n*1_000_000).UTC(), nil
		default: // seconds
			return time.Unix(n, 0).UTC(), nil
		}
	}
	layouts := []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999Z07:00", "2006-01-02 15:04:05"}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("parse CloudStorage time %q", s)
}

func isCSVHeader(rec []string) bool {
	if len(rec) < 5 {
		return false
	}
	hasTime, hasIP, hasOther := false, false, false
	for _, v := range rec {
		l := strings.ToLower(strings.TrimSpace(v))
		switch {
		case strings.Contains(l, "time") || l == "date":
			hasTime = true
		case strings.Contains(l, "ip"):
			hasIP = true
		case strings.Contains(l, "method") || strings.Contains(l, "uri") || strings.Contains(l, "status"):
			hasOther = true
		}
	}
	return hasTime && hasIP && hasOther
}
