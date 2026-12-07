PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS meta (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  ts             TEXT NOT NULL,
  day            TEXT NOT NULL,
  hour           INTEGER NOT NULL,
  site           TEXT NOT NULL,
  host           TEXT NOT NULL,
  path           TEXT NOT NULL,
  path_norm      TEXT NOT NULL,
  method         TEXT NOT NULL,
  status         INTEGER NOT NULL,
  bytes          INTEGER NOT NULL,
  duration_us    INTEGER NOT NULL,
  ip             TEXT NOT NULL,
  ip_hash        TEXT NOT NULL,
  ua             TEXT NOT NULL,
  ua_hash        TEXT NOT NULL,
  referer        TEXT NOT NULL,
  referer_host   TEXT NOT NULL,
  referral_source TEXT NOT NULL,
  referral_kind  TEXT NOT NULL,
  referer_params TEXT NOT NULL,
  client_kind    TEXT NOT NULL,
  vendor         TEXT NOT NULL,
  product        TEXT NOT NULL,
  confidence     TEXT NOT NULL,
  verify_method  TEXT NOT NULL,
  rule_id        TEXT NOT NULL,
  rules_version  TEXT NOT NULL,
  is_noise       INTEGER NOT NULL,
  is_asset       INTEGER NOT NULL,
  is_pageview    INTEGER NOT NULL,
  is_self        INTEGER NOT NULL,
  dedupe_key     TEXT NOT NULL UNIQUE,
  raw_file       TEXT NOT NULL,
  raw_line       INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_events_site_ts    ON events(site, ts);
CREATE INDEX IF NOT EXISTS idx_events_day        ON events(day);
CREATE INDEX IF NOT EXISTS idx_events_kind_day   ON events(client_kind, day);
CREATE INDEX IF NOT EXISTS idx_events_product    ON events(product, day);
CREATE INDEX IF NOT EXISTS idx_events_path       ON events(path);
CREATE INDEX IF NOT EXISTS idx_events_referral   ON events(referral_source, day);
CREATE INDEX IF NOT EXISTS idx_events_flags      ON events(is_noise, is_self, day);

CREATE TABLE IF NOT EXISTS sessions (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  site            TEXT NOT NULL,
  identity        TEXT NOT NULL,
  ip_hash         TEXT NOT NULL,
  ua_hash         TEXT NOT NULL,
  client_kind     TEXT NOT NULL,
  vendor          TEXT NOT NULL,
  product         TEXT NOT NULL,
  confidence      TEXT NOT NULL,
  started_at      TEXT NOT NULL,
  ended_at        TEXT NOT NULL,
  day             TEXT NOT NULL,
  hits            INTEGER NOT NULL,
  pageviews       INTEGER NOT NULL,
  landing_path    TEXT NOT NULL,
  referer_host    TEXT NOT NULL,
  referral_source TEXT NOT NULL,
  referral_kind   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sessions_day  ON sessions(day, site);
CREATE INDEX IF NOT EXISTS idx_sessions_kind ON sessions(client_kind, day);
CREATE INDEX IF NOT EXISTS idx_sessions_ref  ON sessions(referral_source, day);

CREATE TABLE IF NOT EXISTS daily_stats (
  day         TEXT NOT NULL,
  site        TEXT NOT NULL,
  client_kind TEXT NOT NULL,
  vendor      TEXT NOT NULL,
  product     TEXT NOT NULL,
  confidence  TEXT NOT NULL,
  is_noise    INTEGER NOT NULL,
  is_self     INTEGER NOT NULL,
  hits        INTEGER NOT NULL,
  pageviews   INTEGER NOT NULL,
  sessions    INTEGER NOT NULL DEFAULT 0,
  bytes       INTEGER NOT NULL,
  PRIMARY KEY (day, site, client_kind, vendor, product, confidence, is_noise, is_self)
);

CREATE TABLE IF NOT EXISTS hourly_stats (
  day         TEXT NOT NULL,
  hour        INTEGER NOT NULL,
  site        TEXT NOT NULL,
  client_kind TEXT NOT NULL,
  hits        INTEGER NOT NULL,
  pageviews   INTEGER NOT NULL,
  PRIMARY KEY (day, hour, site, client_kind)
);

CREATE TABLE IF NOT EXISTS imported_files (
  path        TEXT PRIMARY KEY,
  size        INTEGER NOT NULL,
  mtime       TEXT NOT NULL,
  imported_at TEXT NOT NULL,
  lines       INTEGER NOT NULL,
  inserted    INTEGER NOT NULL,
  skipped     INTEGER NOT NULL
);
