package logparse

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

type caddyLine struct {
	Level   string          `json:"level"`
	TS      json.RawMessage `json:"ts"`
	Time    string          `json:"time"`
	Logger  string          `json:"logger"`
	Msg     string          `json:"msg"`
	Request struct {
		RemoteIP   string              `json:"remote_ip"`
		ClientIP   string              `json:"client_ip"`
		RemotePort string              `json:"remote_port"`
		Proto      string              `json:"proto"`
		Method     string              `json:"method"`
		Host       string              `json:"host"`
		URI        string              `json:"uri"`
		Headers    map[string][]string `json:"headers"`
		TLS        struct {
			Proto string `json:"proto"`
		} `json:"tls"`
	} `json:"request"`
	Duration float64 `json:"duration"`
	Size     int64   `json:"size"`
	Status   int     `json:"status"`
}

func parseCaddy(s string, loc *time.Location) (*model.RawHit, error) {
	var c caddyLine
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return nil, fmt.Errorf("parse Caddy JSON: %w", err)
	}
	var ts time.Time
	var err error
	if c.Time != "" {
		ts, err = time.Parse(time.RFC3339Nano, c.Time)
	} else if len(c.TS) > 0 {
		var f float64
		if e := json.Unmarshal(c.TS, &f); e == nil {
			sec := int64(f)
			ts = time.Unix(sec, int64((f-float64(sec))*1e9))
		} else {
			var str string
			if e := json.Unmarshal(c.TS, &str); e == nil {
				ts, err = time.Parse(time.RFC3339Nano, str)
			} else {
				err = fmt.Errorf("invalid Caddy ts")
			}
		}
	} else {
		err = fmt.Errorf("Caddy line missing ts")
	}
	if err != nil {
		return nil, err
	}
	if c.Request.Method == "" && c.Status == 0 {
		return nil, ErrSkip
	}
	ip := c.Request.ClientIP
	if ip == "" {
		ip = c.Request.RemoteIP
	}
	host := stripPort(c.Request.Host)
	path := c.Request.URI
	if path == "" {
		path = "/"
	}
	ua, ref := header(c.Request.Headers, "User-Agent"), header(c.Request.Headers, "Referer")
	scheme := ""
	if c.Request.TLS.Proto != "" {
		scheme = "https"
	}
	hit := rawHit(ts, stripPort(ip), host, c.Request.Method, path, c.Request.Proto, ua, ref,
		c.Status, c.Size, time.Duration(c.Duration*float64(time.Second)))
	hit.Scheme = scheme
	return hit, nil
}

func header(h map[string][]string, name string) string {
	if h == nil {
		return ""
	}
	for k, v := range h {
		if strings.EqualFold(k, name) && len(v) > 0 {
			return v[0]
		}
	}
	return ""
}

type traefikLine struct {
	ClientHost            string `json:"ClientHost"`
	ClientAddr            string `json:"ClientAddr"`
	StartUTC              string `json:"StartUTC"`
	Time                  string `json:"time"`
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

func parseTraefikJSON(s string) (*model.RawHit, error) {
	var t traefikLine
	if err := json.Unmarshal([]byte(s), &t); err != nil {
		return nil, err
	}
	tsStr := t.StartUTC
	if tsStr == "" {
		tsStr = t.Time
	}
	if tsStr == "" {
		return nil, fmt.Errorf("missing StartUTC")
	}
	ts, err := time.Parse(time.RFC3339Nano, tsStr)
	if err != nil {
		return nil, fmt.Errorf("parse StartUTC: %w", err)
	}
	ip := t.ClientHost
	if ip == "" {
		ip = stripPort(t.ClientAddr)
	}
	hit := rawHit(ts, ip, stripPort(t.RequestHost), t.RequestMethod, t.RequestPath, t.RequestProtocol,
		t.UserAgent, t.Referer, t.DownstreamStatus, t.DownstreamContentSize, time.Duration(t.Duration))
	hit.Scheme = t.RequestScheme
	return hit, nil
}
