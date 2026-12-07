# crawlog

**从访问日志里看清 AI 爬虫与 AI 访问。**

[English](README.en.md) | 简体中文

[![CI](https://github.com/youerning/crawlog/actions/workflows/ci.yml/badge.svg)](https://github.com/youerning/crawlog/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/youerning/crawlog?display_name=tag&sort=semver)](https://github.com/youerning/crawlog/releases)

crawlog 是一个自托管、日志原生的分析工具，专注于两个通用分析工具答不好的问题：

1. **哪些 AI 爬虫 / Agent 来过、频率如何、抓了哪些页面？**
2. **哪些 AI 应用打开了我的网页，来自哪里？**

与 GoAccess 只保留聚合结果不同，crawlog 保留每一条规范化请求，因此可以下钻某个爬虫的具体路径、还原一次访问，并做日/小时趋势对比。它也不会把训练抓取、用户触发抓取、工具调用 Agent、应用内浏览器、AI 引荐混成一个“AI 流量”数字。

## 核心能力

- **时间序列**：原始事件默认保留 90 天，小时/日聚合永久保留。
- **AI 分类**：GPTBot、OAI-SearchBot、ChatGPT-User、ClaudeBot、PerplexityBot、Bytespider、WorkBuddy/MCP、豆包应用内浏览器、AI 引荐来源分开统计。
- **诚实的置信度**：UA 命中是 `claimed`；命中官方 IP 清单或 rDNS 才升级为 `verified`；没有证据（DeepSeek App、多数 Android WebView）进入 `Unknown WebView`，不猜。
- **多站点**：一份日志里几十个 Host，可按 `sites` 配置归组。
- **单二进制**：Go + 纯 Go SQLite（无 cgo），Vue 看板嵌入二进制。

## 安装

### 二进制

从 [GitHub Releases](https://github.com/youerning/crawlog/releases) 下载对应平台压缩包：

```bash
tar -xzf crawlog_0.1.0_darwin_arm64.tar.gz
cd crawlog_0.1.0_darwin_arm64
./crawlog version
```

Windows 使用 `.zip`，Linux/macOS 使用 `.tar.gz`；每个 release 都附带 `checksums.txt`。

### Docker

镜像发布到 GHCR 和 Docker Hub，支持 `linux/amd64`、`linux/arm64`：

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

镜像内置 `examples/crawlog.yaml`，数据写入 `/data`。使用自己的配置时：

```bash
docker run --rm -p 8080:8080 \
  -v crawlog-data:/data \
  -v "$PWD/crawlog.yaml:/etc/crawlog/crawlog.yaml:ro" \
  ghcr.io/youerning/crawlog:latest
```

镜像标签：`0.1.0`、`0.1`、`v0.1.0`、`latest`。

## 快速开始

需要 Go 1.26+ 与 pnpm。

```bash
make build

# 导入持久数据库并生成自包含的 report.html
./crawlog scan -config examples/crawlog.yaml \
  -input 'access.*.log' -out report.html

# 或保留数据库并启动看板
./crawlog import -config examples/crawlog.yaml -input 'access.*.log'
./crawlog serve  -config examples/crawlog.yaml
# 打开 http://127.0.0.1:8080
```

`scan` / `import` 是幂等的：事件去重键保证重复导入、文件重叠不会重复计数。

![crawlog dashboard](docs/screenshot.png)

## 检测口径

| 类型 | 含义 | 例子 |
|---|---|---|
| `ai_crawler` | 训练 / 索引抓取 | GPTBot、ClaudeBot、PerplexityBot、Bytespider、GoogleOther |
| `ai_fetcher` | 回答问题时实时取页 | ChatGPT-User、OAI-SearchBot、Claude-User、Perplexity-User |
| `ai_agent` | 工具调用 / MCP 客户端 | WorkBuddy、Cursor、Claude Desktop |
| `ai_app` | AI 应用内浏览器 | 豆包（UA + XBridge 双证据）、DeepSeek（仅在有证据时） |
| `other_inapp` | 其他 App 浏览器 / 未归因 WebView | 抖音、微信、Unknown WebView |
| `other_bot` | 搜索引擎与其他爬虫 | Googlebot、Bingbot、Baiduspider |
| `human` | 普通浏览器 | — |

**AI 引荐是独立维度**，不是客户端类型：从 `chatgpt.com` 点进来的浏览器是 `human` + `referral_source = ChatGPT`；豆包应用内打开是 `ai_app` + `referral_source = Doubao`。

置信度：`claimed`（仅 UA）→ `verified`（官方 IP 清单 / rDNS）→ `first_party`（自有信标，规划中）。

## 支持的日志格式

默认 `log_format: auto`，支持：

- **Traefik JSON**（`TRAEFIK`）
- **Apache / Nginx Combined / Common**，含 `VCOMBINED`、`VCOMMON`、`VCOMBINED_PORT`、`VCOMMON_PORT`
- **IIS W3C Extended**（`#Fields:` 驱动，字段顺序可变）
- **Caddy JSON**
- **Traefik CLF**
- **AWS CloudFront / CloudStorage / ELB / ALB / S3**
- **Squid**
- **自定义 GoAccess `%` 格式**
- **gzip 输入**

自动识别规则、样例、字段映射、日期格式和自定义格式语法见 [`docs/FORMATS.md`](docs/FORMATS.md)。

`-format` 可强制指定格式，支持 GoAccess 名称（大小写不敏感）：`COMBINED`、`W3C`、`CADDY`、`AWSALB`…；任何包含 `%` 的值按自定义格式编译。导入器按换行与 NUL 字节切分，能容忍被 NUL 填充/截断的轮转文件。

## 配置

完整示例见 [`examples/crawlog.yaml`](examples/crawlog.yaml)：

```yaml
data_dir: ./data
listen: 127.0.0.1:8080
timezone: Asia/Shanghai

# 日志解析：auto 自动识别；也可写 COMBINED / W3C / CADDY / AWSALB…
log_format: auto
log_timezone: UTC
# date_format: '%d/%b/%Y'
# time_format: '%H:%M:%S'
# datetime_format: '%Y-%m-%dT%H:%M:%S%z'

retention:
  raw_days: 90
  noise_days: 7        # 健康检查原始记录；每日噪音计数永久保留

privacy:
  ip_mode: truncate    # truncate | raw | hash

sites:
  - name: example
    domains: [example.com]
    include_subdomains: true

self_traffic:
  ips: ["203.0.113.10"]

noise:
  uas: []
  paths: []
```

容器可用环境变量覆盖：`CRAWLOG_DATA_DIR`、`CRAWLOG_LISTEN`。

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

`-input` 支持文件、glob、`-`（stdin）。`--update` 会重新读取日志并 upsert 已存在的事件，用于在刷新 IP 快照后把旧事件升级为 `verified`（原始日志里仍有完整 IP）。`reclassify` 只对已存事件重跑规则，不能重新验证（IP 已截断）。

自定义格式示例：

```bash
crawlog import -config crawlog.yaml -input access.log \
  -format '%h %^[%d:%t %^] "%r" %s %b "%R" "%u"' \
  -date-format '%d/%b/%Y' -time-format '%H:%M:%S' -tz Asia/Shanghai
```

### 报告范围

`-input` 决定**导入哪些文件**，不决定**报告包含哪些数据**。`scan` 和 `serve` 始终报告 `data_dir` 里的整个数据库。如果所有输入都未变化，`scan` 会跳过它们并打印现有数据库范围；报告除了 `generated_at` 之外不会变化。

静态 `report.html` 的范围固定，页面上的站点/时间控件会被禁用。需要交互筛选请运行 `crawlog serve`；如果 8080 已被占用，用 `-listen 127.0.0.1:18080`。

只想看单个文件时，给它一个独立数据库：

```yaml
data_dir: ./data-scan
verify:
  snapshot_dir: ./data/ipranges   # 复用主库的 IP 快照
```

```bash
./crawlog scan -config scan-only.yaml -input access.20261207.log -out report1.html
```

需要重读未变化文件时加 `--force`；刷新 `crawlog rules update` 后要重新验证旧事件时加 `--update`。

## 数据模型

1. `events`：每条规范化请求（时间、站点、路径、状态、截断 IP + 哈希、UA、规范化 Referer、分类快照、噪音/静态资源/Pageview 标记、去重键）。
2. `sessions`：30 分钟不活动切分；应用会话允许从纯资源请求开始，并用 Referer 路径兜底落地页。
3. `daily_stats` / `hourly_stats`：看板使用的聚合。

默认保留：原始事件 90 天、噪音 7 天、聚合永久。

## 规则与验证

规则在 [`internal/classify/rules.yaml`](internal/classify/rules.yaml)，编译进二进制；可用 `extra_rules` 加载本地覆盖。

OpenAI / Anthropic / Perplexity / Kimi 的 IP 快照会**内置在二进制中**，离线/Docker 环境开箱即可把已知爬虫标为 `verified`。`<data_dir>/ipranges/` 存在时优先使用本地快照，因此 `crawlog rules update` 仍然可以覆盖内置数据；`verify.rdns: true` 会额外做 rDNS。

查看内置/本地快照日期与前缀数量：

```bash
crawlog rules status -config crawlog.yaml
```

刷新本地快照，或把最新快照写回仓库内置数据：

```bash
crawlog rules update -config crawlog.yaml
make update-ipranges
```

来源 URL、快照日期、刷新方式和归属说明见 [`docs/IPRANGES.md`](docs/IPRANGES.md)。刷新后，用 `--update` 重读日志，旧事件才能重新验证：

```bash
crawlog rules update -config crawlog.yaml
crawlog import -config crawlog.yaml -input 'access.*.log' --update
```

两条刻意排除：

- **Google-Extended 没有 UA**，只是 robots.txt 控制 token，日志里永远不会出现。
- **DeepSeek 没有公开稳定的 App UA**；只有 UA 或 Referer 真的有证据时才归因，否则进入 `Unknown WebView`。

## 隐私

- 默认先验证、后截断：IPv4 `/24`，IPv6 `/48`。
- 每次安装生成 HMAC 盐，对 IP + UA 做哈希用于会话；可用 `privacy.hash_salt` 固定。
- Referer 只保留 `scheme://host/path` + 白名单参数（`utm_*`、`gclid`、XBridge 标记），其余 query 丢弃。
- `ip_mode: raw` 供封禁场景显式开启。
- 无遥测；只有 `rules update` 或开启 rDNS 时才有出站请求。

## 已知限制

- **UA 可伪造**，`claimed` 不等于证明。
- **应用内浏览器会丢信号**：iOS Safari View Controller 与 Safari 无法区分；Android WebView 常常不发 Referer。
- **不是 WAF**：只报告，不拦截。
- **v0.1 只做文件 / stdin 导入**，HTTP ingest 与 Helm 在 v0.2。
- 看板默认看最近 30 天；全量报告用 `scan`。

## 路线图

- **v0.2**：HTTP ingest、Helm、Loki/Elasticsearch、robots.txt 合规与频率告警。
- **v0.3**：可选 first-party JS beacon、Postgres/ClickHouse、多用户。

## 贡献

最有价值的贡献是规则：请附官方来源 URL、真实 UA 样本和测试。见 [`CONTRIBUTING.md`](CONTRIBUTING.md) 与 [`docs/RULES.md`](docs/RULES.md)。

## 许可证

Apache-2.0，见 [`LICENSE`](LICENSE)。
