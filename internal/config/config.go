package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the on-disk configuration for crawlog.
type Config struct {
	DataDir        string      `yaml:"data_dir"`
	Listen         string      `yaml:"listen"`
	Timezone       string      `yaml:"timezone"`
	LogFormat      string      `yaml:"log_format"`
	DateFormat     string      `yaml:"date_format"`
	TimeFormat     string      `yaml:"time_format"`
	DatetimeFormat string      `yaml:"datetime_format"`
	LogTimezone    string      `yaml:"log_timezone"`
	Retention      Retention   `yaml:"retention"`
	Privacy        Privacy     `yaml:"privacy"`
	Verify         Verify      `yaml:"verify"`
	Sites          []Site      `yaml:"sites"`
	SelfTraffic    SelfTraffic `yaml:"self_traffic"`
	Noise          Noise       `yaml:"noise"`
	ExtraRules     []string    `yaml:"extra_rules"`
}

type Retention struct {
	RawDays   int `yaml:"raw_days"`
	NoiseDays int `yaml:"noise_days"`
}

type Privacy struct {
	// IPMode is one of: truncate, raw, hash.
	IPMode   string `yaml:"ip_mode"`
	HashSalt string `yaml:"hash_salt"`
}

type Verify struct {
	RDNS        bool   `yaml:"rdns"`
	SnapshotDir string `yaml:"snapshot_dir"`
}

type Site struct {
	Name              string   `yaml:"name"`
	Timezone          string   `yaml:"timezone"`
	Domains           []string `yaml:"domains"`
	IncludeSubdomains bool     `yaml:"include_subdomains"`
	IPMode            string   `yaml:"ip_mode"`
}

type SelfTraffic struct {
	IPs   []string `yaml:"ips"`
	CIDRs []string `yaml:"cidrs"`
	UAs   []string `yaml:"uas"`
}

type Noise struct {
	UAs   []string `yaml:"uas"`
	Paths []string `yaml:"paths"`
}

// Defaults returns a usable configuration without a config file.
func Defaults() *Config {
	return &Config{
		DataDir:     "./data",
		Listen:      "127.0.0.1:8080",
		Timezone:    "UTC",
		LogFormat:   "auto",
		LogTimezone: "UTC",
		Retention: Retention{
			RawDays:   90,
			NoiseDays: 7,
		},
		Privacy: Privacy{IPMode: "truncate"},
		Verify:  Verify{SnapshotDir: ""},
	}
}

// Load reads a YAML config. A missing path returns defaults, not an error.
func Load(path string) (*Config, error) {
	cfg := Defaults()
	if path == "" {
		cfg.ApplyDefaults()
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg.ApplyDefaults()
			return cfg, nil
		}
		return nil, err
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if v := os.Getenv("CRAWLOG_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("CRAWLOG_LISTEN"); v != "" {
		cfg.Listen = v
	}
	cfg.ApplyDefaults()
	return cfg, nil
}

// ApplyDefaults fills unset fields and validates basic invariants.
func (c *Config) ApplyDefaults() {
	if c.DataDir == "" {
		c.DataDir = "./data"
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8080"
	}
	if c.Timezone == "" {
		c.Timezone = "UTC"
	}
	if c.LogFormat == "" {
		c.LogFormat = "auto"
	}
	if c.LogTimezone == "" {
		c.LogTimezone = "UTC"
	}
	if c.Retention.RawDays <= 0 {
		c.Retention.RawDays = 90
	}
	if c.Retention.NoiseDays <= 0 {
		c.Retention.NoiseDays = 7
	}
	if c.Privacy.IPMode == "" {
		c.Privacy.IPMode = "truncate"
	}
	switch c.Privacy.IPMode {
	case "truncate", "raw", "hash":
	default:
		c.Privacy.IPMode = "truncate"
	}
	if c.Verify.SnapshotDir == "" {
		c.Verify.SnapshotDir = filepath.Join(c.DataDir, "ipranges")
	}
	for i := range c.Sites {
		if c.Sites[i].Timezone == "" {
			c.Sites[i].Timezone = c.Timezone
		}
		if c.Sites[i].IPMode == "" {
			c.Sites[i].IPMode = c.Privacy.IPMode
		}
	}
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "crawlog.db")
}

// SiteFor resolves a request host to a configured site. Unconfigured hosts
// become their own site so multi-tenant logs never lose data.
func (c *Config) SiteFor(host string) Site {
	host = normalizeHost(host)
	for _, s := range c.Sites {
		for _, d := range s.Domains {
			d = normalizeHost(d)
			if host == d {
				return s
			}
			if s.IncludeSubdomains && strings.HasSuffix(host, "."+d) {
				return s
			}
		}
	}
	return Site{Name: host, Timezone: c.Timezone, IPMode: c.Privacy.IPMode}
}

// Location returns the timezone for a site, falling back to the global one.
func (c *Config) Location(s Site) *time.Location {
	tz := s.Timezone
	if tz == "" {
		tz = c.Timezone
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

// IPModeFor returns the effective privacy mode for a site.
func (c *Config) IPModeFor(s Site) string {
	if s.IPMode != "" {
		return s.IPMode
	}
	return c.Privacy.IPMode
}

// SelfMatcher matches operator-owned traffic.
type SelfMatcher struct {
	ips  map[string]bool
	nets []*net.IPNet
	uas  []string
}

func (c *Config) NewSelfMatcher() *SelfMatcher {
	m := &SelfMatcher{ips: make(map[string]bool)}
	for _, ip := range c.SelfTraffic.IPs {
		m.ips[strings.TrimSpace(ip)] = true
	}
	for _, raw := range c.SelfTraffic.CIDRs {
		if _, n, err := net.ParseCIDR(strings.TrimSpace(raw)); err == nil {
			m.nets = append(m.nets, n)
		}
	}
	for _, ua := range c.SelfTraffic.UAs {
		if ua != "" {
			m.uas = append(m.uas, ua)
		}
	}
	return m
}

func (m *SelfMatcher) Match(ip, ua string) bool {
	if ip != "" && m.ips[ip] {
		return true
	}
	parsed := net.ParseIP(ip)
	if parsed != nil {
		for _, n := range m.nets {
			if n.Contains(parsed) {
				return true
			}
		}
	}
	lower := strings.ToLower(ua)
	for _, u := range m.uas {
		if strings.Contains(lower, strings.ToLower(u)) {
			return true
		}
	}
	return false
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	host = strings.TrimSuffix(host, ".")
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host
}
