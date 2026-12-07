# Contributing

Thanks for helping. crawlog is Apache-2.0 and accepts contributions under the same license.

## Development

```bash
# Go tests
go test ./...

# Dashboard
cd web
pnpm install
pnpm build

# Full binary (dashboard included)
make build
```

The Go server embeds `web/dist`; `go build` alone uses the last built dashboard, or the placeholder if it has never been built.

## The most valuable contribution: rules

Every rule must answer three questions:

1. **Who is this?** Vendor, product, and client kind.
2. **What proves it?** An exact UA token or regex, a Referer parameter, or a documentable path pattern.
3. **Who says so?** A first-party URL (vendor docs, robots page, crawler policy). Third-party blogs are not enough for a `verified` claim; they are acceptable for a `claimed` rule if marked as unconfirmed.

Read [`docs/RULES.md`](docs/RULES.md) before editing `internal/classify/rules.yaml`. Add or update tests in `internal/classify/classify_test.go` with a real UA sample.

Do **not** add:

- `Google-Extended` as a UA rule. It has no User-Agent; it only exists in robots.txt.
- A fabricated `Doubaobot`, `DeepSeekBot`, or other vendor crawler name without a first-party source.
- A rule that guesses an app from a generic `; wv)` WebView alone. That belongs in `Unknown WebView`.
- A rule that marks UA-only matches as verified.

## Test fixtures

Do not commit production access logs. They contain real IPs, paths, cookies in query strings, and personal browsing patterns. Extract a minimal line, replace IPs and personal paths with documentation ranges (`203.0.113.0/24`, `example.com`), and add it as an inline test case.

## Privacy invariants

Changes must preserve these:

- Verification happens before IP truncation.
- Raw IP storage is opt-in (`ip_mode: raw`).
- Referer query parameters are allowlisted, not stored wholesale.
- No telemetry or outbound calls at runtime unless the operator runs `rules update` or enables rDNS.

## Commits and PRs

- Keep changes focused; separate rule updates from refactors.
- Explain the user-visible effect and include the rule source URL in the PR description.
- Run `gofmt`, `go test ./...`, and `pnpm build` before submitting.
