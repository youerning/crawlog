package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Filter struct {
	Site string
	From string
	To   string
	Days int // 0 means all time
}

type Snapshot struct {
	Meta      Meta        `json:"meta"`
	Overview  Overview    `json:"overview"`
	Crawlers  Crawlers    `json:"crawlers"`
	Apps      Apps        `json:"apps"`
	Referrals Referrals   `json:"referrals"`
	Content   Content     `json:"content"`
	Events    []EventRow  `json:"events"`
	Unknown   []UnknownUA `json:"unknown"`

	from, to string
}

type Meta struct {
	GeneratedAt  string   `json:"generated_at"`
	RulesVersion string   `json:"rules_version"`
	Sites        []string `json:"sites"`
	MinDay       string   `json:"min_day"`
	MaxDay       string   `json:"max_day"`
	TotalEvents  int64    `json:"total_events"`
}

type Overview struct {
	Totals    Totals        `json:"totals"`
	Trend     []DayPoint    `json:"trend"`
	Kinds     []KindStat    `json:"kinds"`
	Products  []ProductStat `json:"products"`
	Referrals []SourceStat  `json:"referrals"`
}

type Totals struct {
	Hits           int64 `json:"hits"`
	Pageviews      int64 `json:"pageviews"`
	Sessions       int64 `json:"sessions"`
	Visitors       int64 `json:"visitors"`
	AICrawlerHits  int64 `json:"ai_crawler_hits"`
	AIFetcherHits  int64 `json:"ai_fetcher_hits"`
	AIAgentHits    int64 `json:"ai_agent_hits"`
	AIAppSessions  int64 `json:"ai_app_sessions"`
	AIReferralHits int64 `json:"ai_referral_hits"`
	NoiseHits      int64 `json:"noise_hits"`
}

type DayPoint struct {
	Day       string `json:"day"`
	AIHits    int64  `json:"ai_hits"`
	OtherHits int64  `json:"other_hits"`
	Pageviews int64  `json:"pageviews"`
	Sessions  int64  `json:"sessions"`
}

type KindStat struct {
	Kind      string `json:"kind"`
	Hits      int64  `json:"hits"`
	Pageviews int64  `json:"pageviews"`
	Sessions  int64  `json:"sessions"`
}

type ProductStat struct {
	Kind         string `json:"kind"`
	Vendor       string `json:"vendor"`
	Product      string `json:"product"`
	Confidence   string `json:"confidence,omitempty"`
	Hits         int64  `json:"hits"`
	VerifiedHits int64  `json:"verified_hits"`
	ClaimedHits  int64  `json:"claimed_hits"`
	Pageviews    int64  `json:"pageviews"`
	Sessions     int64  `json:"sessions"`
}

type PathStat struct {
	Path      string `json:"path"`
	Hits      int64  `json:"hits"`
	Pageviews int64  `json:"pageviews"`
	Sessions  int64  `json:"sessions"`
}

type SourceStat struct {
	Source    string `json:"source"`
	Kind      string `json:"kind"`
	Hits      int64  `json:"hits"`
	Pageviews int64  `json:"pageviews"`
	Sessions  int64  `json:"sessions"`
}

// TrendSeries is one line in a multi-series trend chart. Data is aligned with
// the snapshot's day range and includes zero-filled days.
type TrendSeries struct {
	Label string  `json:"label"`
	Data  []int64 `json:"data"`
}

type Crawlers struct {
	Products        []ProductStat `json:"products"`
	TopPaths        []PathStat    `json:"top_paths"`
	Timeline        []DayPoint    `json:"timeline"`
	ProductTimeline []TrendSeries `json:"product_timeline"`
	Verified        int64         `json:"verified"`
	Claimed         int64         `json:"claimed"`
}

type Apps struct {
	Products     []ProductStat `json:"products"`
	Landing      []PathStat    `json:"landing"`
	RefererHosts []SourceStat  `json:"referer_hosts"`
	UnknownHits  int64         `json:"unknown_webview_hits"`
	UnknownSess  int64         `json:"unknown_webview_sessions"`
}

type Referrals struct {
	Sources  []SourceStat `json:"sources"`
	Landing  []PathStat   `json:"landing"`
	AIOnly   []SourceStat `json:"ai_only"`
	Timeline []DayPoint   `json:"timeline"`
}

type Content struct {
	TopPaths  []PathStat    `json:"top_paths"`
	Statuses  []StatusStat  `json:"statuses"`
	Robots    int64         `json:"robots"`
	BotRobots []ProductStat `json:"bot_robots"`
	Downloads int64         `json:"downloads"`
}

type StatusStat struct {
	Status int   `json:"status"`
	Hits   int64 `json:"hits"`
}

type EventRow struct {
	TS             string `json:"ts"`
	Site           string `json:"site"`
	Host           string `json:"host"`
	Path           string `json:"path"`
	Method         string `json:"method"`
	Status         int    `json:"status"`
	Bytes          int64  `json:"bytes"`
	IP             string `json:"ip"`
	UA             string `json:"ua"`
	Referer        string `json:"referer"`
	ReferralSource string `json:"referral_source"`
	ReferralKind   string `json:"referral_kind"`
	Kind           string `json:"kind"`
	Vendor         string `json:"vendor"`
	Product        string `json:"product"`
	Confidence     string `json:"confidence"`
	Pageview       bool   `json:"pageview"`
}

type UnknownUA struct {
	UA        string `json:"ua"`
	Kind      string `json:"kind"`
	Hits      int64  `json:"hits"`
	Pageviews int64  `json:"pageviews"`
	LastDay   string `json:"last_day"`
}

func (s *Store) Snapshot(f Filter) (*Snapshot, error) {
	snap := &Snapshot{Meta: Meta{GeneratedAt: time.Now().UTC().Format(time.RFC3339), RulesVersion: ""}}
	if err := s.db.QueryRow(`SELECT COALESCE(MIN(day),''), COALESCE(MAX(day),''), COUNT(*) FROM events`).
		Scan(&snap.Meta.MinDay, &snap.Meta.MaxDay, &snap.Meta.TotalEvents); err != nil {
		return nil, err
	}
	snap.Meta.RulesVersion, _ = s.Meta("rules_version")
	if snap.Meta.MaxDay == "" {
		snap.normalize()
		return snap, nil
	}
	if f.To == "" {
		f.To = snap.Meta.MaxDay
	}
	if f.From == "" {
		if f.Days > 0 {
			t, _ := time.Parse("2006-01-02", f.To)
			f.From = t.AddDate(0, 0, -(f.Days - 1)).Format("2006-01-02")
		} else {
			f.From = snap.Meta.MinDay
		}
	}
	if f.From > f.To {
		f.From, f.To = f.To, f.From
	}
	snap.from, snap.to = f.From, f.To

	sites, err := s.strings(`SELECT site FROM events WHERE day>=? AND day<=? AND site!='' GROUP BY site ORDER BY COUNT(*) DESC LIMIT 50`, f.From, f.To)
	if err != nil {
		return nil, err
	}
	snap.Meta.Sites = sites

	where, args := f.where("")
	if err := s.fillOverview(snap, where, args); err != nil {
		return nil, err
	}
	if err := s.fillCrawlers(snap, where, args); err != nil {
		return nil, err
	}
	if err := s.fillApps(snap, where, args); err != nil {
		return nil, err
	}
	if err := s.fillReferrals(snap, where, args); err != nil {
		return nil, err
	}
	if err := s.fillContent(snap, where, args); err != nil {
		return nil, err
	}
	if err := s.fillEvents(snap, where, args); err != nil {
		return nil, err
	}
	if err := s.fillUnknown(snap, where, args); err != nil {
		return nil, err
	}
	snap.normalize()
	return snap, nil
}

// normalize turns nil slices into empty slices so the JSON API and the SPA
// never receive null where an array is expected.
func (s *Snapshot) normalize() {
	if s.Meta.Sites == nil {
		s.Meta.Sites = []string{}
	}
	if s.Overview.Trend == nil {
		s.Overview.Trend = []DayPoint{}
	}
	if s.Overview.Kinds == nil {
		s.Overview.Kinds = []KindStat{}
	}
	if s.Overview.Products == nil {
		s.Overview.Products = []ProductStat{}
	}
	if s.Overview.Referrals == nil {
		s.Overview.Referrals = []SourceStat{}
	}
	if s.Crawlers.Products == nil {
		s.Crawlers.Products = []ProductStat{}
	}
	if s.Crawlers.TopPaths == nil {
		s.Crawlers.TopPaths = []PathStat{}
	}
	if s.Crawlers.Timeline == nil {
		s.Crawlers.Timeline = []DayPoint{}
	}
	if s.Crawlers.ProductTimeline == nil {
		s.Crawlers.ProductTimeline = []TrendSeries{}
	}
	if s.Apps.Products == nil {
		s.Apps.Products = []ProductStat{}
	}
	if s.Apps.Landing == nil {
		s.Apps.Landing = []PathStat{}
	}
	if s.Apps.RefererHosts == nil {
		s.Apps.RefererHosts = []SourceStat{}
	}
	if s.Referrals.Sources == nil {
		s.Referrals.Sources = []SourceStat{}
	}
	if s.Referrals.Landing == nil {
		s.Referrals.Landing = []PathStat{}
	}
	if s.Referrals.AIOnly == nil {
		s.Referrals.AIOnly = []SourceStat{}
	}
	if s.Referrals.Timeline == nil {
		s.Referrals.Timeline = []DayPoint{}
	}
	if s.Content.TopPaths == nil {
		s.Content.TopPaths = []PathStat{}
	}
	if s.Content.Statuses == nil {
		s.Content.Statuses = []StatusStat{}
	}
	if s.Content.BotRobots == nil {
		s.Content.BotRobots = []ProductStat{}
	}
	if s.Events == nil {
		s.Events = []EventRow{}
	}
	if s.Unknown == nil {
		s.Unknown = []UnknownUA{}
	}
}

func (f Filter) where(alias string) (string, []any) {
	p := ""
	if alias != "" {
		p = alias + "."
	}
	clause := p + "day>=? AND " + p + "day<=?"
	args := []any{f.From, f.To}
	if f.Site != "" {
		clause += " AND " + p + "site=?"
		args = append(args, f.Site)
	}
	return clause, args
}

func (f Filter) whereClean(alias string) (string, []any) {
	clause, args := f.where(alias)
	p := ""
	if alias != "" {
		p = alias + "."
	}
	return clause + " AND " + p + "is_noise=0 AND " + p + "is_self=0", args
}

func (s *Store) fillOverview(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	row := s.db.QueryRow(`SELECT COALESCE(SUM(hits),0), COALESCE(SUM(pageviews),0), COALESCE(SUM(sessions),0)
		FROM daily_stats WHERE `+clean, cargs...)
	if err := row.Scan(&snap.Overview.Totals.Hits, &snap.Overview.Totals.Pageviews, &snap.Overview.Totals.Sessions); err != nil {
		return err
	}
	s.db.QueryRow(`SELECT COUNT(DISTINCT ip_hash) FROM events WHERE `+clean, cargs...).Scan(&snap.Overview.Totals.Visitors)
	s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE `+where+` AND is_noise=1`, args...).Scan(&snap.Overview.Totals.NoiseHits)
	s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE `+clean+` AND referral_kind='ai'`, cargs...).Scan(&snap.Overview.Totals.AIReferralHits)

	kindRows, err := s.db.Query(`SELECT client_kind, SUM(hits), SUM(pageviews), SUM(sessions)
		FROM daily_stats WHERE `+clean+` GROUP BY client_kind ORDER BY SUM(hits) DESC`, cargs...)
	if err != nil {
		return err
	}
	for kindRows.Next() {
		var k KindStat
		if err := kindRows.Scan(&k.Kind, &k.Hits, &k.Pageviews, &k.Sessions); err != nil {
			kindRows.Close()
			return err
		}
		snap.Overview.Kinds = append(snap.Overview.Kinds, k)
		switch k.Kind {
		case "ai_crawler":
			snap.Overview.Totals.AICrawlerHits = k.Hits
		case "ai_fetcher":
			snap.Overview.Totals.AIFetcherHits = k.Hits
		case "ai_agent":
			snap.Overview.Totals.AIAgentHits = k.Hits
		case "ai_app":
			snap.Overview.Totals.AIAppSessions = k.Sessions
		}
	}
	kindRows.Close()

	trendRows, err := s.db.Query(`SELECT day,
		SUM(CASE WHEN client_kind IN ('ai_crawler','ai_fetcher','ai_agent','ai_app') THEN hits ELSE 0 END),
		SUM(CASE WHEN client_kind NOT IN ('ai_crawler','ai_fetcher','ai_agent','ai_app') THEN hits ELSE 0 END),
		SUM(pageviews), SUM(sessions)
		FROM daily_stats WHERE `+clean+` GROUP BY day ORDER BY day`, cargs...)
	if err != nil {
		return err
	}
	byDay := map[string]DayPoint{}
	for trendRows.Next() {
		var d DayPoint
		if err := trendRows.Scan(&d.Day, &d.AIHits, &d.OtherHits, &d.Pageviews, &d.Sessions); err != nil {
			trendRows.Close()
			return err
		}
		byDay[d.Day] = d
	}
	trendRows.Close()
	snap.Overview.Trend = fillDays(snap.from, snap.to, byDay)

	products, err := s.products(clean+` AND client_kind IN ('ai_crawler','ai_fetcher','ai_agent','ai_app')`, cargs, 50)
	if err != nil {
		return err
	}
	snap.Overview.Products = products

	refs, err := s.sources(clean, cargs)
	if err != nil {
		return err
	}
	aiRefs := make([]SourceStat, 0, len(refs))
	for _, r := range refs {
		if r.Kind == "ai" {
			aiRefs = append(aiRefs, r)
		}
	}
	if len(aiRefs) > 5 {
		aiRefs = aiRefs[:5]
	}
	snap.Overview.Referrals = aiRefs
	return nil
}

func (s *Store) fillCrawlers(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	products, err := s.products(clean+` AND client_kind IN ('ai_crawler','ai_fetcher')`, cargs, 100)
	if err != nil {
		return err
	}
	snap.Crawlers.Products = products
	for _, p := range products {
		snap.Crawlers.Verified += p.VerifiedHits
		snap.Crawlers.Claimed += p.ClaimedHits
	}
	paths, err := s.paths(`SELECT path_norm, COUNT(*), SUM(is_pageview) FROM events WHERE `+clean+
		` AND client_kind IN ('ai_crawler','ai_fetcher') GROUP BY path_norm ORDER BY COUNT(*) DESC LIMIT 20`, cargs)
	if err != nil {
		return err
	}
	snap.Crawlers.TopPaths = paths
	byDay := map[string]DayPoint{}
	rows, err := s.db.Query(`SELECT day, SUM(hits), SUM(pageviews) FROM daily_stats WHERE `+clean+
		` AND client_kind IN ('ai_crawler','ai_fetcher') GROUP BY day ORDER BY day`, cargs...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var d DayPoint
		if err := rows.Scan(&d.Day, &d.AIHits, &d.Pageviews); err != nil {
			rows.Close()
			return err
		}
		byDay[d.Day] = d
	}
	rows.Close()
	snap.Crawlers.Timeline = fillDays(snap.from, snap.to, byDay)
	productTimeline, err := s.crawlerProductTimeline(snap, clean, cargs)
	if err != nil {
		return err
	}
	snap.Crawlers.ProductTimeline = productTimeline
	return nil
}

// crawlerProductTimeline builds one trend line per top product so the crawler
// page can show how individual products move over time, instead of a single
// aggregate. Products outside the top 8 are folded into "其他" to keep the
// legend readable while preserving the total.
func (s *Store) crawlerProductTimeline(snap *Snapshot, clean string, args []any) ([]TrendSeries, error) {
	days := snap.Crawlers.Timeline
	dayIdx := make(map[string]int, len(days))
	for i, d := range days {
		dayIdx[d.Day] = i
	}

	type productKey struct{ kind, vendor, product string }
	const maxSeries = 8
	products := snap.Crawlers.Products
	if len(products) > maxSeries {
		products = products[:maxSeries]
	}
	selected := make(map[productKey]int, len(products))
	series := make([]TrendSeries, 0, len(products)+1)
	for _, p := range products {
		label := p.Product
		switch {
		case p.Vendor != "" && p.Product != "":
			label = p.Vendor + " · " + p.Product
		case label == "":
			label = p.Vendor
		}
		if label == "" {
			label = "Unknown"
		}
		selected[productKey{p.Kind, p.Vendor, p.Product}] = len(series)
		series = append(series, TrendSeries{Label: label, Data: make([]int64, len(days))})
	}

	rows, err := s.db.Query(`SELECT client_kind, vendor, product, day, SUM(hits)
		FROM daily_stats WHERE `+clean+
		` AND client_kind IN ('ai_crawler','ai_fetcher')
		GROUP BY client_kind, vendor, product, day`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	other := make([]int64, len(days))
	hasOther := false
	for rows.Next() {
		var kind, vendor, product, day string
		var hits int64
		if err := rows.Scan(&kind, &vendor, &product, &day, &hits); err != nil {
			return nil, err
		}
		i, ok := dayIdx[day]
		if !ok {
			continue
		}
		if si, ok := selected[productKey{kind, vendor, product}]; ok {
			series[si].Data[i] += hits
		} else {
			other[i] += hits
			hasOther = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if hasOther {
		series = append(series, TrendSeries{Label: "其他", Data: other})
	}
	return series, nil
}

func (s *Store) fillApps(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	products, err := s.products(clean+` AND client_kind='ai_app'`, cargs, 100)
	if err != nil {
		return err
	}
	snap.Apps.Products = products
	sw, sargs := fSessions(where, args, "ai_app")
	landing, err := s.paths(`SELECT landing_path, COUNT(*), SUM(pageviews) FROM sessions WHERE `+sw+
		` GROUP BY landing_path ORDER BY COUNT(*) DESC LIMIT 20`, sargs)
	if err != nil {
		return err
	}
	for i := range landing {
		landing[i].Sessions = landing[i].Hits
	}
	snap.Apps.Landing = landing
	hosts, err := s.sourcesFrom(`SELECT COALESCE(referer_host,''), COUNT(*), SUM(is_pageview) FROM events WHERE `+clean+
		` AND client_kind='ai_app' AND referer_host!='' GROUP BY referer_host ORDER BY COUNT(*) DESC LIMIT 20`, cargs)
	if err != nil {
		return err
	}
	snap.Apps.RefererHosts = hosts
	s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE `+clean+` AND client_kind='other_inapp' AND product='Unknown WebView'`, cargs...).
		Scan(&snap.Apps.UnknownHits)
	swOther, sargsOther := fSessions(where, args, "other_inapp")
	s.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE `+swOther+` AND product='Unknown WebView'`, sargsOther...).
		Scan(&snap.Apps.UnknownSess)
	return nil
}

func (s *Store) fillReferrals(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	refs, err := s.sources(clean, cargs)
	if err != nil {
		return err
	}
	snap.Referrals.Sources = refs
	for _, r := range refs {
		if r.Kind == "ai" {
			snap.Referrals.AIOnly = append(snap.Referrals.AIOnly, r)
		}
	}
	paths, err := s.referralLanding(clean, cargs)
	if err != nil {
		return err
	}
	snap.Referrals.Landing = paths
	byDay := map[string]DayPoint{}
	rows, err := s.db.Query(`SELECT day, COUNT(*), SUM(is_pageview) FROM events WHERE `+clean+
		` AND referral_kind='ai' GROUP BY day ORDER BY day`, cargs...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var d DayPoint
		if err := rows.Scan(&d.Day, &d.AIHits, &d.Pageviews); err != nil {
			rows.Close()
			return err
		}
		byDay[d.Day] = d
	}
	rows.Close()
	snap.Referrals.Timeline = fillDays(snap.from, snap.to, byDay)
	return nil
}

// referralLanding derives the landing path from the normalized Referer. This
// is more reliable than the requested path for app browsers, which often only
// request assets after the landing page has already left the log window.
func (s *Store) referralLanding(where string, args []any) ([]PathStat, error) {
	rows, err := s.db.Query(`SELECT referer, COUNT(*) FROM events WHERE `+where+
		` AND referral_kind='ai' GROUP BY referer`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int64{}
	for rows.Next() {
		var ref string
		var n int64
		if err := rows.Scan(&ref, &n); err != nil {
			return nil, err
		}
		p := "/"
		if u, err := url.Parse(ref); err == nil && u.Path != "" {
			p = u.Path
		}
		counts[p] += n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]PathStat, 0, len(counts))
	for p, n := range counts {
		out = append(out, PathStat{Path: p, Hits: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hits > out[j].Hits })
	if len(out) > 20 {
		out = out[:20]
	}
	return out, nil
}

func (s *Store) fillContent(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	paths, err := s.paths(`SELECT path_norm, COUNT(*), SUM(is_pageview) FROM events WHERE `+clean+
		` AND is_pageview=1 GROUP BY path_norm ORDER BY COUNT(*) DESC LIMIT 30`, cargs)
	if err != nil {
		return err
	}
	snap.Content.TopPaths = paths
	rows, err := s.db.Query(`SELECT status, COUNT(*) FROM events WHERE `+clean+` GROUP BY status ORDER BY COUNT(*) DESC LIMIT 20`, cargs...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var st StatusStat
		if err := rows.Scan(&st.Status, &st.Hits); err != nil {
			rows.Close()
			return err
		}
		snap.Content.Statuses = append(snap.Content.Statuses, st)
	}
	rows.Close()
	s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE `+clean+` AND path_norm='/robots.txt'`, cargs...).Scan(&snap.Content.Robots)
	s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE `+clean+` AND path_norm LIKE '%.pdf'`, cargs...).Scan(&snap.Content.Downloads)
	rows2, err := s.db.Query(`SELECT client_kind, vendor, product, confidence, COUNT(*), 0, 0, 0
		FROM events WHERE `+clean+` AND path_norm='/robots.txt' AND client_kind LIKE 'ai_%'
		GROUP BY client_kind, vendor, product, confidence ORDER BY COUNT(*) DESC LIMIT 20`, cargs...)
	if err != nil {
		return err
	}
	for rows2.Next() {
		var p ProductStat
		if err := rows2.Scan(&p.Kind, &p.Vendor, &p.Product, &p.Confidence, &p.Hits, &p.VerifiedHits, &p.ClaimedHits, &p.Pageviews); err != nil {
			rows2.Close()
			return err
		}
		snap.Content.BotRobots = append(snap.Content.BotRobots, p)
	}
	rows2.Close()
	return nil
}

func (s *Store) fillEvents(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	rows, err := s.db.Query(`SELECT ts, site, host, path, method, status, bytes, ip, ua, referer,
		referral_source, referral_kind, client_kind, vendor, product, confidence, is_pageview
		FROM events WHERE `+clean+` ORDER BY ts DESC LIMIT 200`, cargs...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var e EventRow
		var pv int
		if err := rows.Scan(&e.TS, &e.Site, &e.Host, &e.Path, &e.Method, &e.Status, &e.Bytes,
			&e.IP, &e.UA, &e.Referer, &e.ReferralSource, &e.ReferralKind, &e.Kind, &e.Vendor,
			&e.Product, &e.Confidence, &pv); err != nil {
			return err
		}
		e.Pageview = pv == 1
		snap.Events = append(snap.Events, e)
	}
	return rows.Err()
}

func (s *Store) fillUnknown(snap *Snapshot, where string, args []any) error {
	clean, cargs := addClean(where, args)
	rows, err := s.db.Query(`SELECT ua, client_kind, COUNT(*), SUM(is_pageview), MAX(day)
		FROM events WHERE `+clean+` AND client_kind IN ('other_bot','other_inapp','unknown')
		GROUP BY ua, client_kind ORDER BY SUM(is_pageview) DESC, COUNT(*) DESC LIMIT 50`, cargs...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var u UnknownUA
		if err := rows.Scan(&u.UA, &u.Kind, &u.Hits, &u.Pageviews, &u.LastDay); err != nil {
			return err
		}
		snap.Unknown = append(snap.Unknown, u)
	}
	return rows.Err()
}

func addClean(where string, args []any) (string, []any) {
	// The caller's where already covers day/site only.
	return where + " AND is_noise=0 AND is_self=0", args
}

func fSessions(where string, args []any, kind string) (string, []any) {
	// where is "day>=? AND day<=? [AND site=?]" because fillApps passes the
	// unfiltered filter clause.
	return where + " AND client_kind=?", append(append([]any{}, args...), kind)
}

func (s *Store) products(cond string, args []any, limit int) ([]ProductStat, error) {
	q := `SELECT client_kind, vendor, product,
		COALESCE(SUM(hits),0),
		COALESCE(SUM(CASE WHEN confidence='verified' THEN hits ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN confidence!='verified' THEN hits ELSE 0 END),0),
		COALESCE(SUM(pageviews),0),
		COALESCE(SUM(sessions),0)
		FROM daily_stats WHERE ` + cond + ` GROUP BY client_kind, vendor, product ORDER BY SUM(hits) DESC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProductStat
	for rows.Next() {
		var p ProductStat
		if err := rows.Scan(&p.Kind, &p.Vendor, &p.Product, &p.Hits, &p.VerifiedHits, &p.ClaimedHits, &p.Pageviews, &p.Sessions); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) paths(q string, args []any) ([]PathStat, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PathStat
	for rows.Next() {
		var p PathStat
		var pv sql.NullInt64
		if err := rows.Scan(&p.Path, &p.Hits, &pv); err != nil {
			return nil, err
		}
		p.Pageviews = pv.Int64
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) sources(where string, args []any) ([]SourceStat, error) {
	q := `SELECT referral_source,
		MAX(referral_kind),
		COUNT(*),
		SUM(is_pageview)
		FROM events WHERE ` + where + ` AND referral_source!=''
		GROUP BY referral_source ORDER BY COUNT(*) DESC LIMIT 50`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceStat
	for rows.Next() {
		var x SourceStat
		if err := rows.Scan(&x.Source, &x.Kind, &x.Hits, &x.Pageviews); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Attach session counts from the sessions table.
	sw, sargs := sessionWhere(where, args)
	sessRows, err := s.db.Query(`SELECT referral_source, COUNT(*) FROM sessions WHERE `+sw+
		` AND referral_source!='' GROUP BY referral_source`, sargs...)
	if err != nil {
		return out, nil
	}
	defer sessRows.Close()
	counts := map[string]int64{}
	for sessRows.Next() {
		var src string
		var n int64
		if err := sessRows.Scan(&src, &n); err == nil {
			counts[src] = n
		}
	}
	for i := range out {
		out[i].Sessions = counts[out[i].Source]
	}
	return out, nil
}

func sessionWhere(where string, args []any) (string, []any) {
	// where is day/site only; sessions has no is_noise/is_self.
	w := strings.ReplaceAll(where, "is_noise=0 AND is_self=0", "1=1")
	return w, args
}

func (s *Store) sourcesFrom(q string, args []any) ([]SourceStat, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceStat
	for rows.Next() {
		var x SourceStat
		var pv sql.NullInt64
		if err := rows.Scan(&x.Source, &x.Hits, &pv); err != nil {
			return nil, err
		}
		x.Pageviews = pv.Int64
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Store) strings(q string, args ...any) ([]string, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func fillDays(from, to string, byDay map[string]DayPoint) []DayPoint {
	start, err1 := time.Parse("2006-01-02", from)
	end, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil || end.Before(start) {
		keys := make([]string, 0, len(byDay))
		for k := range byDay {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]DayPoint, 0, len(keys))
		for _, k := range keys {
			out = append(out, byDay[k])
		}
		return out
	}
	out := []DayPoint{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		p, ok := byDay[key]
		if !ok {
			p = DayPoint{Day: key}
		}
		out = append(out, p)
	}
	return out
}
