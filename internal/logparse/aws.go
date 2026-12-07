package logparse

import (
	"fmt"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

func parseAWSAlb(s string) (*model.RawHit, error) {
	t, err := splitFields(s)
	if err != nil {
		return nil, err
	}
	if len(t) < 14 {
		return nil, fmt.Errorf("short ALB line: %d fields", len(t))
	}
	ts, err := time.Parse(time.RFC3339Nano, t[1])
	if err != nil {
		return nil, fmt.Errorf("parse ALB time %q: %w", t[1], err)
	}
	req := t[12]
	ua := dash(t[13])
	method, path, proto, host, scheme := parseRequestLine(req)
	if host == "" && len(t) > 18 {
		host = dash(t[18])
	}
	if scheme == "" && len(t) > 15 && t[15] != "-" {
		scheme = "https"
	}
	hit := rawHit(ts, stripPort(t[3]), host, method, path, proto, ua, "",
		parseInt(t[8]), parseSize(t[11]), sumSeconds(t[5], t[6], t[7]))
	hit.Scheme = scheme
	return hit, nil
}

func parseAWSElb(s string) (*model.RawHit, error) {
	t, err := splitFields(s)
	if err != nil {
		return nil, err
	}
	if len(t) < 12 {
		return nil, fmt.Errorf("short ELB line: %d fields", len(t))
	}
	ts, err := time.Parse(time.RFC3339Nano, t[0])
	if err != nil {
		return nil, fmt.Errorf("parse ELB time %q: %w", t[0], err)
	}
	req := t[11]
	ua := ""
	if len(t) > 12 {
		ua = dash(t[12])
	}
	method, path, proto, host, scheme := parseRequestLine(req)
	if scheme == "" && len(t) > 14 && t[14] != "-" {
		scheme = "https"
	}
	hit := rawHit(ts, stripPort(t[2]), host, method, path, proto, ua, "",
		parseInt(t[7]), parseSize(t[10]), sumSeconds(t[4], t[5], t[6]))
	hit.Scheme = scheme
	return hit, nil
}

func parseAWSS3(s string) (*model.RawHit, error) {
	t, err := splitFields(s)
	if err != nil {
		return nil, err
	}
	if len(t) < 12 {
		return nil, fmt.Errorf("short S3 line: %d fields", len(t))
	}
	ts, err := time.Parse("02/Jan/2006:15:04:05 -0700", t[2])
	if err != nil {
		return nil, fmt.Errorf("parse S3 time %q: %w", t[2], err)
	}
	req := t[8]
	method, path, proto, urlHost, scheme := parseRequestLine(req)
	host := ""
	if len(t) > 22 {
		host = dash(t[22])
	}
	if host == "" {
		host = dash(t[1])
	}
	if host == "" {
		host = urlHost
	}
	host = stripPort(host)
	ref, ua := "", ""
	if len(t) > 15 {
		ref = dash(t[15])
	}
	if len(t) > 16 {
		ua = dash(t[16])
	}
	dur := time.Duration(0)
	if len(t) > 13 {
		dur = durationFromMs(t[13])
	}
	hit := rawHit(ts, t[3], host, method, path, proto, ua, ref,
		parseInt(t[9]), parseSize(t[11]), dur)
	hit.Scheme = scheme
	return hit, nil
}

func sumSeconds(vals ...string) time.Duration {
	var total float64
	for _, v := range vals {
		if v == "" || v == "-" {
			continue
		}
		total += parseFloat(v)
	}
	return time.Duration(total * float64(time.Second))
}

func firstNonDash(vals ...string) string {
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" && v != "-" {
			return v
		}
	}
	return ""
}
