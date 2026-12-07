# IP 快照

crawlog 用厂商公开发布的 IP 清单把爬虫身份从 `claimed` 升级为 `verified`。一份快照会随二进制一起发布，因此离线环境和 Docker 镜像开箱即可验证；本地 `<data_dir>/ipranges/` 快照存在时优先使用。

## 当前内置快照

| Provider key | 厂商 / 爬虫 | 来源 | 更新时间 (UTC) | 前缀数 |
|---|---|---|---|---:|
| `openai-gptbot` | OpenAI GPTBot | https://openai.com/gptbot.json | 2026-12-07 07:48 | 18 |
| `openai-searchbot` | OpenAI OAI-SearchBot | https://openai.com/searchbot.json | 2026-12-07 07:48 | 39 |
| `openai-chatgpt-user` | OpenAI ChatGPT-User | https://openai.com/chatgpt-user.json | 2026-12-07 07:48 | 366 |
| `anthropic` | Anthropic ClaudeBot / Claude-User | https://claude.com/crawling/bots.json | 2026-12-07 07:48 | 14 |
| `perplexity-bot` | PerplexityBot | https://www.perplexity.ai/perplexitybot.json | 2026-11-18 16:30 | 21 |
| `perplexity-user` | Perplexity-User | https://www.perplexity.ai/perplexity-user.json | 2026-10-28 16:48 | 10 |
| `kimi` | Moonshot KimiBot / Kimi-User | https://www.kimi.ai/policies/kimibot.json 等 3 个文件 | 2026-12-07 07:48 | 4 |

文件位于 [`internal/verify/ipranges/`](../internal/verify/ipranges/)，通过 `go:embed` 编译进二进制。

## 优先级

1. `<data_dir>/ipranges/<key>.json`（用户执行过 `crawlog rules update`）
2. 内置快照
3. 两者都没有 → 该规则保持 `claimed`

本地文件如果损坏或没有任何有效前缀，会自动回退到内置快照。

## 查看状态

```bash
crawlog rules status -config examples/crawlog.yaml
```

输出示例：

```text
PROVIDER              EMBEDDED           LOCAL              PREFIXES
anthropic             2026-12-07 07:48   —                  14
perplexity-bot        2026-11-18 16:30   —                  21
perplexity-user       2026-10-28 16:48   —                  10
```

`EMBEDDED` 是随二进制发布的快照，`LOCAL` 是 `<data_dir>/ipranges/` 里的覆盖文件；`PREFIXES` 是实际生效的前缀数。

## 刷新

刷新本地快照：

```bash
crawlog rules update -config examples/crawlog.yaml
```

把最新数据写回仓库内置快照：

```bash
make update-ipranges
# 等价于：
# go run ./cmd/crawlog rules update -config examples/crawlog.yaml \
#   -out internal/verify/ipranges
```

提交前建议检查：

```bash
crawlog rules status -config examples/crawlog.yaml
git diff --stat internal/verify/ipranges
```

刷新后，已有事件需要用 `--update` 重读日志才能重新验证（截断后的 IP 无法再次验证）：

```bash
crawlog import -config examples/crawlog.yaml -input 'access.*.log' --update
```

## 归属与维护

- 快照来自上表中的厂商公开文档；文件内保留 `sources` 字段和 `updated_at`。
- 这些列表会变化，建议每月执行一次 `make update-ipranges`，并关注 `crawlog rules status` 的日期。
- 如果某厂商变更条款或不再允许再分发，删除对应的内置文件即可；用户仍可以通过 `crawlog rules update` 在本地获取。
- 自动化的定时 PR 更新尚未启用；当前是手动维护。
