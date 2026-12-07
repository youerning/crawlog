# crawlog

**AI crawler & visitor analytics from access logs.**

[简体中文](README.md) | English

[![CI](https://github.com/youerning/crawlog/actions/workflows/ci.yml/badge.svg)](https://github.com/youerning/crawlog/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/youerning/crawlog?display_name=tag&sort=semver)](https://github.com/youerning/crawlog/releases)

crawlog is a self-hosted, log-native analytics tool focused on two questions that general web analytics tools answer badly:

1. **Which AI crawlers and agents visited my site, how often, and what did they read?**
2. **Which AI apps opened my pages, and where did the visit come from?**

![crawlog dashboard](docs/screenshot.png)

Unlike GoAccess-style tools that only keep aggregates, crawlog keeps every normalized request, so you can drill into a crawler's exact paths, replay a session, and compare day over day. It also refuses to collapse everything into one meaningless "AI traffic" number: training crawlers, user-triggered fetchers, tool-calling agents, in-app browsers, and AI referrals are separate populations with separate confidence levels.

## Why another analytics tool?

- **Time series, not just totals.** Raw events are retained (90 days by default) and hourly/daily rollups are kept forever.
- **AI-specific taxonomy.** GPTBot, OAI-SearchBot, ChatGPT-User, ClaudeBot, PerplexityBot, Bytespider, WorkBuddy/MCP clients, Doubao's in-app browser, and AI referral sources are different things.
- **Honest attribution.** A User-Agent match is `claimed`; a published IP range or reverse-DNS match upgrades it to `verified`. When there is no evidence (DeepSeek app, most Android WebViews), the visit goes to `Unknown WebView` instead of being guessed.
- **Multi-site by design.** One log stream can contain dozens of Hosts; configure site aliases and get per-site reports.
- **No cgo, no external database.** A single Go binary embeds the dashboard and uses SQLite.

## Install

### Binary

Download the archive for your platform from [GitHub Releases](https://github.com/youerning/crawlog/releases):

```bash
tar -xzf crawlog_0.1.0_darwin_arm64.tar.gz
cd crawlog_0.1.0_darwin_arm64
./crawlog version
```

Windows uses `.zip`; Linux/macOS use `.tar.gz`; every release includes `checksums.txt`.

### Docker

Images are published to GHCR and Docker Hub for `linux/amd64` and `linux/arm64`:

```bash
# GHCR
docker run --rm -p 8080:8080 \
  -v crawlog-data:/data \
  ghcr.io/youerning/crawlog:latest

# Docker Hub
docker run --rm -p 8080:8080 \
  -v crawlog-data:/data \
  youerning/crawlog:latest
```

The image includes `examples/crawlog.yaml`; data is written to `/data`. To use your own config:

```bash
docker run --rm -p 8080:8080 \
  -v crawlog-data:/data \
  -v "$PWD/crawlog.yaml:/etc/crawlog/crawlog.yaml:ro" \
  ghcr.io/youerning/crawlog:latest
```

Image tags: `0.1.0`, `0.1`, `v0.1.0`, `latest`.

## Quick start

Requirements: Go 1.26+, pnpm (for the dashboard build).

```bash
make build

# Import into the persistent database and write a self-contained report.html
./crawlog scan -config examples/crawlog.yaml \
  -input 'access.*.log' -out report.html

# Or keep a database and run the live dashboard
./crawlog import -config examples/crawlog.yaml -input 'access.*.log'
./crawlog serve  -config examples/crawlog.yaml
# open http://127.0.0.1:8080
```

`scan` and `import` are idempotent: a unique dedupe key prevents double counting when files overlap or are re-imported.

## What it detects

| Client kind | Meaning | Examples |
|---|---|---|
| `ai_crawler` | Training / indexing crawler | GPTBot, ClaudeBot, PerplexityBot, Bytespider, GoogleOther |
| `ai_fetcher` | User-triggered fetch while answering | ChatGPT-User, OAI-SearchBot, Claude-User, Perplexity-User |
| `ai_agent` | Tool-calling agent / MCP client | WorkBuddy, Cursor, Claude Desktop |
| `ai_app` | AI app in-app browser | Doubao (UA + XBridge evidence), DeepSeek (evidence only) |
| `other_inapp` | Other app browser / unattributed WebView | Douyin, WeChat, Unknown WebView |
| `other_bot` | Search engines and other bots | Googlebot, Bingbot, Baiduspider |
| `human` | Regular browser traffic | — |

AI referrals are a **separate dimension**, not a client kind. A human clicking a link from `chatgpt.com` is `human` with `referral_source = ChatGPT`; a Doubao in-app visit is `ai_app` with `referral_source = Doubao`.

Confidence:

- `claimed` — only the User-Agent matched.
- `verified` — matched a published IP list or a verified reverse-DNS suffix.
- `first_party` — reserved for first-party signals (JS beacon, planned).

## Supported log formats

The default `log_format: auto` supports:

- **Traefik JSON** (`TRAEFIK`)
- **Apache / nginx Combined / Common**, including `VCOMBINED`, `VCOMMON`, `VCOMBINED_PORT`, `VCOMMON_PORT`
- **IIS W3C Extended** (`#Fields:` driven, any column order)
- **Caddy JSON**
- **Traefik CLF**
- **AWS CloudFront / CloudStorage / ELB / ALB / S3**
- **Squid**
- **Custom GoAccess `%` formats**
- **gzip input**

Auto-detection rules, samples, field mapping, date formats, and custom-format syntax are in [`docs/FORMATS.md`](docs/FORMATS.md).

`-format` forces a format and accepts GoAccess names case-insensitively (`COMBINED`, `W3C`, `CADDY`, `AWSALB`, …). Any value containing `%` is compiled as a custom format. NUL-padded/corrupted rotated files are tolerated: the importer splits on both newline and NUL bytes and skips malformed fragments.

## Configuration

See [`examples/crawlog.yaml`](examples/crawlog.yaml) for the full file. The important parts:

```yaml
data_dir: ./data
listen: 127.0.0.1:8080
timezone: Asia/Shanghai

# Log parsing: auto, or COMBINED / W3C / CADDY / AWSALB…
log_format: auto
log_timezone: UTC
# date_format: '%d/%b/%Y'
# time_format: '%H:%M:%S'
# datetime_format: '%Y-%m-%dT%H:%M:%S%z'

retention:
  raw_days: 90
  noise_days: 7        # health-check rows; daily noise counts stay forever

privacy:
  ip_mode: truncate    # truncate | raw | hash

sites:
  - name: example
    domains: [example.com]
    include_subdomains: true

self_traffic:
  ips: ["203.0.113.10"]

noise:
  uas: []              # built-ins already cover Gatus, kube probes, etc.
  paths: []
```

Environment overrides for containers: `CRAWLOG_DATA_DIR`, `CRAWLOG_LISTEN`.

## CLI

```text
crawlog scan   -config crawlog.yaml -input 'access.*.log' -out report.html [-format auto|COMBINED|W3C|CADDY|...]
crawlog import -config crawlog.yaml -input 'access.*.log' [--update] [--prune] [-format ...]
crawlog serve  -config crawlog.yaml [-listen 127.0.0.1:8080]
crawlog prune  -config crawlog.yaml
crawlog reclassify -config crawlog.yaml
crawlog rules  update -config crawlog.yaml [-out dir]
crawlog rules  status -config crawlog.yaml
crawlog version
```

Inputs may be files, globs, or `-` for stdin. `import` skips unchanged files by size + mtime; use `--force` to re-read. `--update` re-reads logs and upserts existing events, which is how a refreshed IP snapshot upgrades old events to `verified` (the raw log line still has the full address). `reclassify` re-applies rules to stored events without re-reading logs, but it cannot re-verify because the exact IP is already truncated.

Custom format example:

```bash
crawlog import -config crawlog.yaml -input access.log \
  -format '%h %^[%d:%t %^] "%r" %s %b "%R" "%u"' \
  -date-format '%d/%b/%Y' -time-format '%H:%M:%S' -tz Asia/Shanghai
```

`scan` writes a **single-file HTML report** with all data embedded (`window.__CRAWLOG_DATA__`). No server, no network calls; open it locally or attach it to an issue.

### Reporting scope

`-input` selects **what to import**, not **what the report covers**. `scan` and `serve` always report the whole database in `data_dir`. If every input is unchanged, `scan` skips them and prints the existing database range; the report is then identical apart from `generated_at`.

A static `report.html` has a fixed scope and its site/range controls are intentionally disabled. Run `crawlog serve` for interactive filtering; if port 8080 is already in use, pass `-listen 127.0.0.1:18080`.

To report a single file in isolation, give it a separate database:

```yaml
data_dir: ./data-scan
verify:
  snapshot_dir: ./data/ipranges   # reuse the main IP snapshots
```

```bash
./crawlog scan -config scan-only.yaml -input access.20261207.log -out report1.html
```

Use `--force` to re-read unchanged files, and `--update` to re-verify existing events after `crawlog rules update`.

`serve` exposes:

- `GET /api/snapshot?site=&from=&to=&days=30` — everything the dashboard needs.
- `GET /api/healthz`

## Data model

Three layers in SQLite:

1. `events` — one row per normalized request: timestamp, site/host/path, method/status/bytes, truncated IP + salted hash, UA, normalized Referer + allowlisted params, client kind, product, confidence, noise/asset/pageview flags, dedupe key.
2. `sessions` — 30-minute inactivity sessions, rebuilt after import. App sessions can start from an asset-only hit because the landing request may leave the log window; the normalized Referer path is used as a fallback landing page.
3. `daily_stats` / `hourly_stats` — rollups used by the dashboard; sessions are attached per day/site/kind/vendor/product.

Retention defaults: raw events 90 days, noise events 7 days, rollups forever. `crawlog prune` applies retention.

## Rules and verification

Rules live in [`internal/classify/rules.yaml`](internal/classify/rules.yaml) and are embedded in the binary. Each rule carries vendor, product, client kind, match conditions (UA regex, Referer regex, Referer parameter, path), optional verification, and a source URL.

Add local rules with:

```yaml
extra_rules:
  - ./rules.local.yaml
```

OpenAI / Anthropic / Perplexity / Kimi IP snapshots are **embedded in the binary**, so offline and Docker installs can mark known crawlers as `verified` out of the box. A local `<data_dir>/ipranges/` snapshot takes precedence, so `crawlog rules update` can still override the embedded data; `verify.rdns: true` additionally performs reverse-DNS checks during import (network access).

Inspect embedded and local snapshot dates and prefix counts:

```bash
crawlog rules status -config crawlog.yaml
```

Refresh the local snapshot, or write the latest data back to the repository:

```bash
crawlog rules update -config crawlog.yaml
make update-ipranges
```

See [`docs/IPRANGES.md`](docs/IPRANGES.md) for source URLs, snapshot dates, refresh instructions, and attribution. After refreshing snapshots, re-read the logs so existing events can be re-verified:

```bash
crawlog rules update -config crawlog.yaml
crawlog import -config crawlog.yaml -input 'access.*.log' --update
```

`--update` uses the raw address from the log line, so it can upgrade `claimed` to `verified`. `crawlog reclassify` is for rule-only changes; it cannot re-verify a truncated IP.

Two deliberate exclusions:

- **Google-Extended has no User-Agent.** It is a robots.txt control token only and can never appear in a log.
- **DeepSeek has no stable public app UA.** A third-party UA database records `DeepSeek Chat/...`, but it is not confirmed by DeepSeek. Such traffic is only attributed when the UA or a Referer signal actually matches; otherwise it becomes `Unknown WebView`.

## Privacy

- IPs are verified before storage, then truncated by default: IPv4 `/24`, IPv6 `/48`.
- A per-install HMAC salt hashes IP + UA for sessionisation. The salt is generated on first run (or pinned via `privacy.hash_salt`).
- Referer is stored as `scheme://host/path` plus an allowlist of parameters (`utm_*`, `gclid`, XBridge markers). Other query parameters are dropped.
- `ip_mode: raw` is available for blocking workflows, but it is an explicit operator decision.
- No telemetry, no outbound calls unless you run `rules update` or enable rDNS.

## Architecture

- **Go** single binary; `modernc.org/sqlite` (pure Go, no cgo).
- **Vue 3 + Vite** dashboard, built into one HTML file and embedded with `go:embed`.
- **SQLite** with WAL, batched inserts, and full session/rollup rebuilds after import. The current sample volume (~31k events/day; ~10k clean) is three orders of magnitude below where SQLite becomes a problem.

Design decisions are recorded in [`docs/adr/`](docs/adr) and terminology in [`GLOSSARY.md`](GLOSSARY.md).

## Limitations

- **UA is spoofable.** `claimed` is not proof. Use IP snapshots/rDNS where vendors publish them; CN vendors mostly do not.
- **In-app browsers strip signals.** iOS Safari View Controller is indistinguishable from Safari; Android WebViews often send no Referer. Absence of evidence is reported as unknown.
- **Not a WAF.** crawlog reports; it does not block.
- **v0.1 ingests files/stdin**, not a live stream. HTTP ingest and Helm are v0.2.
- **Dashboards default to the last 30 days**; use the range selector or `scan` for all-time reports.

## Roadmap

- **v0.2** — HTTP ingest (`POST /ingest`), Helm chart, Loki/Elasticsearch source, robots.txt compliance and frequency alerts.
- **v0.3** — optional first-party JS beacon, Postgres/ClickHouse backend, multi-user auth.

## Contributing

Rule contributions are the most valuable kind: include a first-party source URL, a real UA sample, and tests. See [`CONTRIBUTING.md`](CONTRIBUTING.md) and [`docs/RULES.md`](docs/RULES.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).
