# AGENTS.md

crawlog 是一个自托管的 AI 爬虫/访问分析工具：Go CLI + SQLite + 内嵌 Vue 看板。
`README.md` 是中文主文档，`README.en.md` 是英文版。

## 命令

- `make build` — 先构建 Vue 看板，再构建 Go 二进制。修改 `web/` 后必须执行。
- `make build-go` — 只用已提交的 `web/dist/index.html` 构建 Go 二进制。
- `make test`（`go test ./...`）、`make vet`、`make fmt`（gofmt + vet）。
- 聚焦测试：
  - `go test ./internal/logparse -run TestFormats`
  - `go test ./internal/verify`
  - `go test ./internal/importer -run TestOpenLogGzip`
- 前端开发：`make dev-web`；生产构建：`cd web && pnpm build`
  （pnpm 10 / Node 26）。
- Release 配置校验：`goreleaser check` 或
  `go run github.com/goreleaser/goreleaser/v2@latest check`。
- Docker：`docker build -t crawlog:dev .`；`docker compose up --build`。

## 架构

- `cmd/crawlog` 是唯一入口。`scan`/`import` 写入持久库；`serve` 提供看板；
  `rules update|status` 管理 IP 快照；`reclassify` 重跑规则。
- `internal/logparse` 是有状态 Reader（自动识别、W3C/CloudFront `#Fields:`、
  gzip）。`internal/importer` 每个文件创建一个 Reader。
- `internal/pipeline` 做规范化/富化；`internal/classify` 放 YAML 规则；
  `internal/verify` 做 IP 快照/rDNS 验证；`internal/store` 负责 SQLite 的
  events/sessions/rollups；`internal/server`、`internal/report` 输出数据。
- `web/` 是 Vue 3 + Vite 单文件看板；`web/embed.go` 把 `web/dist` 嵌进二进制。

## 注意事项

- `web/dist/index.html` 是提交进仓库的。`go build` 会用它；改了 UI 不跑
  `make build`，`serve` 看到的还是旧看板。
- `scan`/`serve` 报告的是整个 `data_dir` 数据库，`-input` 只决定导入哪些文件。
  `--force` 重读；`--update` upsert 并重新验证。`reclassify` 无法重新验证已截断的 IP。
- `internal/verify/ipranges/*.json` 是内置快照。本地 `<data_dir>/ipranges/` 优先；
  `make update-ipranges` 会重写内置文件（联网 + 改动提交数据），要有意识地执行。
- `.gitignore` 用 `/crawlog` 忽略根目录二进制。不要改成裸 `crawlog`：那会忽略
  `cmd/crawlog/`，导致构建失败。
- 不要提交 `*.log`、`data/`、`report*.html`；仓库里的 `access.*.log` 是本地样本，
  含真实域名/IP。测试请用合成 fixture。
- 不要在提交文件里加入已被移除的客户域名或站点；历史已重写移除。
  `examples/crawlog.yaml` 故意只保留 `yuangouchang.com`，不要从本地样本日志补回其他站点。
- `Dockerfile.release` 供 GoReleaser `dockers_v2` 使用，复制的是
  `linux/<arch>/crawlog`；不要改成 `COPY crawlog`。
- Go module 是 `github.com/youerning/crawlog`；换 owner 要同步改 `go.mod`
  和所有 import。
- 发布：改 `cmd/crawlog/main.go` 的版本号，提交，打 `vX.Y.Z` tag，推送。
  tag workflow 会构建 6 个平台二进制 + 多架构 GHCR/Docker Hub 镜像；使用
  `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` secrets（缺失时只推 GHCR）。
  稳定版本会移动 `latest`/`0.1` tag。

## 领域规则

- AI crawler / fetcher / agent / app 要分开；AI referral 是来源维度，不是客户端
  类型。不要合并成一个“AI 流量”数字。
- `Google-Extended` 没有 UA，永远不要加 UA 规则。DeepSeek App 没有稳定 UA；
  只有证据时才归因，否则进 `Unknown WebView`。
- 新增规则必须带第一方来源 URL 和真实 UA 测试
  （`internal/classify/classify_test.go`）；见 `docs/RULES.md`。
- 默认隐私：IPv4 `/24`、IPv6 `/48`、IP+UA 加盐哈希。除非显式
  `ip_mode: raw`，不要存原始 IP。
- 更多：`docs/FORMATS.md`、`docs/IPRANGES.md`、`GLOSSARY.md`、`docs/adr/`。
