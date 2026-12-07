package logparse

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

// parseSquid handles the native Squid access.log layout:
// timestamp elapsed client result/status bytes method URL user hierarchy type
func parseSquid(s string) (*model.RawHit, error) {
	t, err := splitFields(s)
	if err != nil {
		return nil, err
	}
	if len(t) < 7 {
		return nil, fmt.Errorf("short Squid line: %d fields", len(t))
	}
	f := parseFloat(t[0])
	sec := int64(f)
	nsec := int64(math.Round((f - float64(sec)) * 1e9))
	ts := time.Unix(sec, nsec).UTC()
	status := 0
	if i := strings.LastIndexByte(t[3], '/'); i >= 0 {
		status = parseInt(t[3][i+1:])
	}
	method, path, proto, host, scheme := parseRequestLine(t[5] + " " + t[6])
	if proto == "" {
		proto = "HTTP/1.1"
	}
	hit := rawHit(ts, t[2], host, method, path, proto, "", "", status, parseSize(t[4]),
		durationFromMs(t[1]))
	hit.Scheme = scheme
	return hit, nil
}
