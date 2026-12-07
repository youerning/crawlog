# Rule reference

Rules live in [`internal/classify/rules.yaml`](../internal/classify/rules.yaml) and are embedded into the binary. Local overrides can be loaded with `extra_rules` in the config; a local rule with the same `id` replaces the built-in and is matched first.

## Schema

```yaml
version: "2026.12.07"
rules:
  - id: openai-gptbot                 # stable, kebab-case
    vendor: OpenAI
    product: GPTBot
    kind: ai_crawler                  # see kinds below
    match:
      ua_regex: 'GPTBot/'             # case-insensitive
      # ua_contains: ['...']          # fast substring match
      # referer_regex: '...'
      # referer_contains: ['...']
      # referer_param: use_xbridge3   # key must exist
      # path_regex: '...'
    verify:
      ip_list: openai-gptbot          # snapshot key
      # rdns: googlebot.com           # DNS suffix
    source: https://developers.openai.com/api/docs/bots
```

All specified match conditions must be true (logical AND). Rules are evaluated top-to-bottom; first match wins.

## Kinds

| Kind | Use for |
|---|---|
| `ai_crawler` | Training / indexing crawlers (GPTBot, ClaudeBot, Bytespider) |
| `ai_fetcher` | User-triggered fetchers (ChatGPT-User, OAI-SearchBot, Perplexity-User) |
| `ai_agent` | Tool-calling agents / MCP clients (WorkBuddy, Cursor) |
| `ai_app` | AI app in-app browsers (Doubao) |
| `other_inapp` | Non-AI app browsers and Unknown WebView |
| `other_bot` | Search engine and other crawlers |

## Verification

- `ip_list` reads `<data_dir>/ipranges/<key>.json`, populated by `crawlog rules update`. The file may contain any JSON shape with CIDR or IP strings; the fetcher extracts them recursively.
- `rdns` performs a reverse lookup and checks the suffix. Forward-confirmed rDNS is a v0.2 improvement.
- Without either, the identity stays `claimed`. This is the correct outcome for vendors that publish no ranges.

## Ordering

Put specific rules before generic ones:

1. AI crawlers / fetchers / agents / apps
2. Other in-app browsers, with `unknown-webview` last
3. Search engine bots
4. Generic fallback lives in code (`other_bot`, then `human`)

`doubao-xbridge` is a good example of a lower-priority evidence rule: it matches a Referer parameter even when the app UA has been stripped. It must come after the direct UA rule so the direct match wins.

## Known traps

- **Google-Extended** is not a crawler UA; do not add it.
- **Baiduspider-render** is still Baiduspider; a substring rule is enough.
- **User-triggered fetchers** may ignore robots.txt. Verification should be IP-based where possible.
- **CN vendors** (Alibaba, Zhipu, Tencent, DeepSeek) publish little or no crawler documentation. Mark them `claimed` and say so in the rule comment.
- **`aweme`** is Douyin, not Doubao. Do not attribute it to an AI product.
- **UAs are spoofable.** A rule says "claimed identity"; only verification changes that.

## Testing

Add a case to `internal/classify/classify_test.go`:

```go
{"doubao", doubaoUA, model.KindAIApp, "Doubao"},
```

For Referer-based rules, also assert `ParseReferer` yields the expected source/kind and that `Classify` receives the parsed params.
