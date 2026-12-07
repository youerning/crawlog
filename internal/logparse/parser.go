package logparse

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/crawlog/crawlog/internal/model"
)

// SplitLog splits on both newlines and NUL bytes. Some log collectors pad
// rotated files with NULs; splitting on NUL recovers the JSON fragments.
func SplitLog(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i, b := range data {
		if b == '\n' || b == 0 || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// Parse auto-detects Traefik JSON and nginx combined formats.
func Parse(line []byte, file string, lineNo int) (*model.RawHit, error) {
	trimmed := bytes.TrimSpace(line)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("empty line")
	}
	if trimmed[0] == '{' {
		return parseTraefik(trimmed, file, lineNo)
	}
	return parseNginx(string(trimmed), file, lineNo)
}

type traefikLine struct {
	ClientHost            string `json:"ClientHost"`
	StartUTC              string `json:"StartUTC"`
	RequestHost           string `json:"RequestHost"`
	RequestPath           string `json:"RequestPath"`
	RequestMethod         string `json:"RequestMethod"`
	DownstreamStatus      int    `json:"DownstreamStatus"`
	DownstreamContentSize int64  `json:"DownstreamContentSize"`
	Duration              int64  `json:"Duration"`
	RequestScheme         string `json:"RequestScheme"`
	RequestProtocol       string `json:"RequestProtocol"`
	UserAgent             string `json:"request_User-Agent"`
	Referer               string `json:"request_Referer"`
}

func parseTraefik(line []byte, file string, lineNo int) (*model.RawHit, error) {
	var t traefikLine
	if err := json.Unmarshal(line, &t); err != nil {
		return nil, err
	}
	if t.StartUTC == "" {
		return nil, fmt.Errorf("missing StartUTC")
	}
	ts, err := time.Parse(time.RFC3339Nano, t.StartUTC)
	if err != nil {
		return nil, fmt.Errorf("parse StartUTC: %w", err)
	}
	return &model.RawHit{
		TS:       ts.UTC(),
		Host:     t.RequestHost,
		Path:     t.RequestPath,
		Method:   strings.ToUpper(t.RequestMethod),
		Status:   t.DownstreamStatus,
		Bytes:    t.DownstreamContentSize,
		Duration: time.Duration(t.Duration),
		IP:       t.ClientHost,
		UA:       t.UserAgent,
		Referer:  t.Referer,
		Scheme:   t.RequestScheme,
		Protocol: t.RequestProtocol,
		File:     file,
		Line:     lineNo,
	}, nil
}

// Combined Log Format / nginx default:
// 127.0.0.1 - - [10/Oct/2000:13:55:36 -0700] "GET /apache_pb.gif HTTP/1.0" 200 2326 "http://example.com/" "Mozilla/5.0"
var nginxCombined = `^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) ([^"]*?) (HTTP/[0-9.]+)" (\d{3}) (\d+|-) "([^"]*)" "([^"]*)"`

func parseNginx(line string, file string, lineNo int) (*model.RawHit, error) {
	m := nginxRe.FindStringSubmatch(line)
	if m == nil {
		return nil, fmt.Errorf("unrecognized log format")
	}
	ts, err := time.Parse("02/Jan/2006:15:04:05 -0700", m[2])
	if err != nil {
		return nil, fmt.Errorf("parse time: %w", err)
	}
	status, _ := strconv.Atoi(m[6])
	var size int64
	if m[7] != "-" {
		size, _ = strconv.ParseInt(m[7], 10, 64)
	}
	return &model.RawHit{
		TS:       ts.UTC(),
		Host:     "", // Combined Log Format has no Host; site is resolved per import.
		Path:     m[4],
		Method:   strings.ToUpper(m[3]),
		Status:   status,
		Bytes:    size,
		IP:       m[1],
		Referer:  m[8],
		UA:       m[9],
		Protocol: m[5],
		File:     file,
		Line:     lineNo,
	}, nil
}
