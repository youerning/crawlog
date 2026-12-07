package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/youerning/crawlog/internal/model"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Meta(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

func (s *Store) SetMeta(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Salt returns the persisted hashing salt, generating one on first use.
func (s *Store) Salt() (string, error) {
	if v, err := s.Meta("hash_salt"); err != nil {
		return "", err
	} else if v != "" {
		return v, nil
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	v := hex.EncodeToString(b[:])
	if err := s.SetMeta("hash_salt", v); err != nil {
		return "", err
	}
	return v, nil
}

func Hash(salt, value string) string {
	m := hmac.New(sha256.New, []byte(salt))
	m.Write([]byte(value))
	return hex.EncodeToString(m.Sum(nil))
}

const insertEventSQL = `INSERT OR IGNORE INTO events (
 ts, day, hour, site, host, path, path_norm, method, status, bytes, duration_us,
 ip, ip_hash, ua, ua_hash, referer, referer_host, referral_source, referral_kind,
 referer_params, client_kind, vendor, product, confidence, verify_method, rule_id,
 rules_version, is_noise, is_asset, is_pageview, is_self, dedupe_key, raw_file, raw_line
) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`

const upsertEventSQL = `INSERT INTO events (
 ts, day, hour, site, host, path, path_norm, method, status, bytes, duration_us,
 ip, ip_hash, ua, ua_hash, referer, referer_host, referral_source, referral_kind,
 referer_params, client_kind, vendor, product, confidence, verify_method, rule_id,
 rules_version, is_noise, is_asset, is_pageview, is_self, dedupe_key, raw_file, raw_line
) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(dedupe_key) DO UPDATE SET
 ts=excluded.ts, day=excluded.day, hour=excluded.hour, site=excluded.site,
 host=excluded.host, path=excluded.path, path_norm=excluded.path_norm,
 method=excluded.method, status=excluded.status, bytes=excluded.bytes,
 duration_us=excluded.duration_us, ip=excluded.ip, ip_hash=excluded.ip_hash,
 ua=excluded.ua, ua_hash=excluded.ua_hash, referer=excluded.referer,
 referer_host=excluded.referer_host, referral_source=excluded.referral_source,
 referral_kind=excluded.referral_kind, referer_params=excluded.referer_params,
 client_kind=excluded.client_kind, vendor=excluded.vendor, product=excluded.product,
 confidence=excluded.confidence, verify_method=excluded.verify_method,
 rule_id=excluded.rule_id, rules_version=excluded.rules_version,
 is_noise=excluded.is_noise, is_asset=excluded.is_asset,
 is_pageview=excluded.is_pageview, is_self=excluded.is_self,
 raw_file=excluded.raw_file, raw_line=excluded.raw_line`

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// InsertEvents inserts a batch in one transaction and returns the number of
// rows actually inserted (duplicates are ignored).
func (s *Store) InsertEvents(events []model.Event) (int, error) {
	return s.writeEvents(events, insertEventSQL)
}

// UpsertEvents inserts or updates existing rows by dedupe key. Re-importing
// with this path is how a refreshed IP snapshot upgrades older events to
// verified, because the raw log line still has the full address.
func (s *Store) UpsertEvents(events []model.Event) (int, error) {
	return s.writeEvents(events, upsertEventSQL)
}

func (s *Store) writeEvents(events []model.Event, query string) (int, error) {
	if len(events) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	inserted := 0
	for _, e := range events {
		res, err := stmt.Exec(
			e.TS.UTC().Format(time.RFC3339Nano), e.Day, e.Hour, e.Site, e.Host, e.Path, e.PathNorm, e.Method,
			e.Status, e.Bytes, e.DurationUS, e.IP, e.IPHash, e.UA, e.UAHash, e.Referer,
			e.RefererHost, e.ReferralSource, e.ReferralKind, e.RefererParams, e.Kind, e.Vendor,
			e.Product, e.Confidence, e.VerifyMethod, e.RuleID, e.RulesVersion,
			b2i(e.IsNoise), b2i(e.IsAsset), b2i(e.IsPageview), b2i(e.IsSelf),
			e.DedupeKey, e.RawFile, e.RawLine,
		)
		if err != nil {
			return inserted, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			inserted++
		}
	}
	return inserted, tx.Commit()
}

type FileState struct {
	Size  int64
	MTime time.Time
}

type DBStats struct {
	MinDay string
	MaxDay string
	Events int64
}

// DBStats returns the stored event range, used to explain what a report
// actually covers when every input file was skipped as unchanged.
func (s *Store) DBStats() (DBStats, error) {
	var st DBStats
	err := s.db.QueryRow(`SELECT COALESCE(MIN(day),''), COALESCE(MAX(day),''), COUNT(*) FROM events`).
		Scan(&st.MinDay, &st.MaxDay, &st.Events)
	return st, err
}

func (s *Store) FileState(path string) (FileState, bool, error) {
	var size int64
	var mtime string
	err := s.db.QueryRow(`SELECT size, mtime FROM imported_files WHERE path=?`, path).Scan(&size, &mtime)
	if err == sql.ErrNoRows {
		return FileState{}, false, nil
	}
	if err != nil {
		return FileState{}, false, err
	}
	t, _ := time.Parse(time.RFC3339Nano, mtime)
	return FileState{Size: size, MTime: t}, true, nil
}

func (s *Store) MarkFile(path string, size int64, mtime time.Time, lines, inserted, skipped int) error {
	_, err := s.db.Exec(`INSERT INTO imported_files(path,size,mtime,imported_at,lines,inserted,skipped)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(path) DO UPDATE SET size=excluded.size, mtime=excluded.mtime,
		imported_at=excluded.imported_at, lines=excluded.lines, inserted=excluded.inserted, skipped=excluded.skipped`,
		path, size, mtime.UTC().Format(time.RFC3339Nano), time.Now().UTC().Format(time.RFC3339Nano), lines, inserted, skipped)
	return err
}

// RebuildSessions recomputes sessions for every site from the event table.
// It is intentionally a full rebuild: the data volume is small, and it makes
// imports idempotent and order-independent.
func (s *Store) RebuildSessions() error {
	rows, err := s.db.Query(`
		SELECT site, ip_hash, ua_hash, ts, day, path_norm, is_pageview, client_kind,
		       vendor, product, confidence, referer, referer_host, referral_source, referral_kind
		FROM events
		WHERE is_noise=0 AND (is_pageview=1 OR client_kind IN
		      ('ai_crawler','ai_fetcher','ai_agent','ai_app','other_inapp','other_bot'))
		ORDER BY site, ip_hash, ua_hash, ts`)
	if err != nil {
		return err
	}
	type session struct {
		site, identity, ipHash, uaHash string
		kind, vendor, product, conf    string
		started, ended, day            string
		hits, pageviews                int
		landing                        string
		firstPath, landingPV, refPath  string
		refHost, refSource, refKind    string
	}
	var sessions []session
	var cur *session
	var curKey string
	var last time.Time
	flush := func() {
		if cur != nil && cur.hits > 0 {
			cur.landing = cur.landingPV
			if cur.landing == "" {
				cur.landing = cur.refPath
			}
			if cur.landing == "" {
				cur.landing = cur.firstPath
			}
			sessions = append(sessions, *cur)
		}
		cur = nil
	}
	for rows.Next() {
		var site, ipHash, uaHash, ts, day, path, kind, vendor, product, conf, referer, refHost, refSource, refKind string
		var isPV int
		if err := rows.Scan(&site, &ipHash, &uaHash, &ts, &day, &path, &isPV, &kind,
			&vendor, &product, &conf, &referer, &refHost, &refSource, &refKind); err != nil {
			rows.Close()
			return err
		}
		t, _ := time.Parse(time.RFC3339Nano, ts)
		key := site + "\x00" + ipHash + "\x00" + uaHash
		if cur == nil || key != curKey || t.Sub(last) > 30*time.Minute {
			flush()
			cur = &session{
				site: site, identity: ipHash + "|" + uaHash, ipHash: ipHash, uaHash: uaHash,
				kind: kind, vendor: vendor, product: product, conf: conf,
				started: ts, ended: ts, day: day,
			}
			curKey = key
		}
		cur.ended = ts
		cur.hits++
		if cur.firstPath == "" {
			cur.firstPath = path
		}
		if isPV == 1 {
			cur.pageviews++
			if cur.landingPV == "" {
				cur.landingPV = path
			}
		}
		if cur.refHost == "" && refHost != "" {
			cur.refHost, cur.refSource, cur.refKind = refHost, refSource, refKind
		}
		if cur.refPath == "" && referer != "" {
			if u, err := url.Parse(referer); err == nil && u.Path != "" {
				cur.refPath = u.Path
			}
		}
		if kindRank(kind) > kindRank(cur.kind) {
			cur.kind, cur.vendor, cur.product = kind, vendor, product
		}
		if confidenceRank(conf) > confidenceRank(cur.conf) {
			cur.conf = conf
		}
		last = t
	}
	err = rows.Err()
	rows.Close()
	flush()
	if err != nil {
		return err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM sessions`); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO sessions
		(site,identity,ip_hash,ua_hash,client_kind,vendor,product,confidence,started_at,ended_at,day,hits,pageviews,landing_path,referer_host,referral_source,referral_kind)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, x := range sessions {
		if _, err := stmt.Exec(x.site, x.identity, x.ipHash, x.uaHash, x.kind, x.vendor, x.product, x.conf,
			x.started, x.ended, x.day, x.hits, x.pageviews, x.landing, x.refHost, x.refSource, x.refKind); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func kindRank(k string) int {
	switch k {
	case model.KindAIApp:
		return 8
	case model.KindAIAgent:
		return 7
	case model.KindAIFetcher:
		return 6
	case model.KindAICrawler:
		return 5
	case model.KindOtherInApp:
		return 4
	case model.KindOtherBot:
		return 3
	case model.KindHuman:
		return 2
	default:
		return 1
	}
}

func confidenceRank(c string) int {
	switch c {
	case model.ConfidenceVerified:
		return 3
	case model.ConfidenceFirstParty:
		return 2
	default:
		return 1
	}
}

func (s *Store) RebuildRollups() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	statements := []string{
		`DELETE FROM daily_stats`,
		`INSERT INTO daily_stats(day,site,client_kind,vendor,product,confidence,is_noise,is_self,hits,pageviews,sessions,bytes)
		 SELECT day,site,client_kind,vendor,product,confidence,is_noise,is_self,COUNT(*),SUM(is_pageview),0,SUM(bytes)
		 FROM events GROUP BY day,site,client_kind,vendor,product,confidence,is_noise,is_self`,
		`UPDATE daily_stats AS d SET sessions = COALESCE((
		   SELECT COUNT(*) FROM sessions s
		   WHERE s.day=d.day AND s.site=d.site AND s.client_kind=d.client_kind AND s.vendor=d.vendor AND s.product=d.product),0)`,
		`DELETE FROM hourly_stats`,
		`INSERT INTO hourly_stats(day,hour,site,client_kind,hits,pageviews)
		 SELECT day,hour,site,client_kind,COUNT(*),SUM(is_pageview)
		 FROM events WHERE is_noise=0 AND is_self=0 GROUP BY day,hour,site,client_kind`,
	}
	for _, q := range statements {
		if _, err := tx.Exec(q); err != nil {
			return fmt.Errorf("rollup: %w", err)
		}
	}
	return tx.Commit()
}

// Prune deletes raw events beyond retention. Rollups are kept forever.
func (s *Store) Prune(rawDays, noiseDays int) (int64, error) {
	now := time.Now().UTC()
	rawCutoff := now.AddDate(0, 0, -rawDays).Format("2006-01-02")
	noiseCutoff := now.AddDate(0, 0, -noiseDays).Format("2006-01-02")
	var deleted int64
	for _, q := range []struct {
		sql string
		arg string
	}{
		{`DELETE FROM events WHERE day < ?`, rawCutoff},
		{`DELETE FROM events WHERE is_noise=1 AND day < ?`, noiseCutoff},
		{`DELETE FROM sessions WHERE day < ?`, rawCutoff},
	} {
		res, err := s.db.Exec(q.sql, q.arg)
		if err != nil {
			return deleted, err
		}
		n, _ := res.RowsAffected()
		deleted += n
	}
	if _, err := s.db.Exec(`PRAGMA optimize`); err != nil {
		return deleted, nil
	}
	return deleted, nil
}
