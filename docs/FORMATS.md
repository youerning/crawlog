# 日志格式

crawlog 默认 `log_format: auto`，按文件逐行识别。也可以用 `-format` 强制指定 GoAccess 格式名或自定义格式。

```bash
crawlog import -config crawlog.yaml -input access.log
crawlog import -config crawlog.yaml -input access.log -format W3C
crawlog scan   -config crawlog.yaml -input 'access.*.log.gz' -format CADDY -out report.html
```

`-format` 大小写不敏感，接受 GoAccess 名称、常见别名，或包含 `%` 的自定义格式字符串。

## 支持的格式

| GoAccess 名称 | 别名 | 说明 |
|---|---|---|
| `COMBINED` | `NCSA`, `NGINX`, `APACHE`, `CLF` | Nginx/Apache Combined |
| `VCOMBINED` | — | Combined + 行首 vhost |
| `VCOMBINED_PORT` | — | Combined + 行首 `vhost:port` |
| `COMMON` | — | Common Log Format，无 referer/UA |
| `VCOMMON` | — | Common + vhost |
| `VCOMMON_PORT` | — | Common + `vhost:port` |
| `W3C` | `IIS` | IIS W3C Extended，`#Fields:` 驱动 |
| `CLOUDFRONT` | `CLOUDFRONT_STANDARD` | AWS CloudFront，`#Fields:` + Tab |
| `CLOUDSTORAGE` | `GCS`, `GOOGLE_CLOUD_STORAGE` | Google Cloud Storage CSV |
| `AWSELB` | `ELB` | AWS Classic ELB |
| `AWSALB` | `ALB` | AWS Application Load Balancer |
| `AWSS3` | `S3` | AWS S3 access log |
| `SQUID` | — | Squid native `access.log` |
| `CADDY` | `CADDY_JSON` | Caddy JSON（`local/info`） |
| `TRAEFIKCLF` | `TRAEFIK_CLF` | Traefik 的 CLF 变体 |
| `TRAEFIK` | `TRAEFIKJSON` | crawlog 扩展：Traefik JSON access log |

`Google-Extended` 不是日志格式；它只是 robots.txt 控制 token，没有 UA。

## 自动识别

`auto` 模式下按以下顺序判断：

1. `#Fields:` → 根据字段名区分 `W3C` 和 `CLOUDFRONT`。
2. `{` → 顶层键 `ClientHost`/`StartUTC` 为 Traefik JSON；含 `request` + `status`/`duration` 为 Caddy JSON。
3. 含 `REST.GET.OBJECT` 等 → AWS S3。
4. 含 `TCP_MISS/200` 等 → Squid。
5. Tab 分隔且字段数 ≥ 6 → CloudFront legacy。
6. 以引号开头的 CSV → CloudStorage。
7. 首个字段为 `http`/`https`/`h2` + ISO 时间 → ALB。
8. 首个字段为 ISO 时间且第三字段带端口 → Classic ELB。
9. 首个字段是 IP、第四个字段是 CLF 日期 → Combined/Common。
10. 首个字段是 vhost、第二个是 IP、第五个是 CLF 日期 → VCombined/VCommon。
11. 末尾字段以 `ms` 结尾且字段数 ≥ 13 → Traefik CLF。

歧义格式（Combined vs VCombined、ELB vs ALB）建议显式 `-format`。

## 样例

### Combined

```text
203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /about?x=1 HTTP/1.1" 200 2326 "https://example.com/" "Mozilla/5.0"
```

### W3C

```text
#Fields: date time s-ip cs-method cs-uri-stem cs-uri-query s-port cs-username c-ip cs(User-Agent) cs(Referer) sc-status sc-substatus sc-win32-status time-taken
2026-12-07 05:55:36 10.0.0.1 GET /about x=1 443 - 203.0.113.9 Mozilla/5.0+(compatible) https%3A%2F%2Fexample.com%2F 200 0 0 12
```

- `c-ip` → 客户端 IP
- `cs-uri-stem` + `cs-uri-query` → 路径
- `cs(User-Agent)` / `cs(Referer)` 会做 URL decode
- `time-taken` 单位是毫秒
- W3C 时间按 `log_timezone` 解释，默认 UTC

### CloudFront

```text
#Fields: date	time	x-edge-location	sc-bytes	c-ip	cs-method	cs(Host)	cs-uri-stem	sc-status	cs(Referer)	cs(User-Agent)	cs-uri-query	cs(Cookie)	x-edge-result-type	x-edge-request-id	x-host-header	cs-protocol	cs-bytes	time-taken	x-forwarded-for	ssl-protocol	ssl-cipher	x-edge-response-result-type	cs-protocol-version	fle-status	fle-encrypted-fields
2026-12-07	05:55:36	LAX1	123	203.0.113.9	GET	www.example.com	/foo	200	https%3A%2F%2Fexample.com%2F	Mozilla%2F5.0	a=1	-	Hit	abc	-	https	45	0.012	-	TLSv1.2	ECDHE	-	HTTP/2.0	-	-
```

- `time-taken` 单位是秒
- `cs(Host)` → 站点
- `cs(User-Agent)` / `cs(Referer)` 会做 URL decode

### CloudStorage

```text
"2026-12-07T05:55:36.123456Z","203.0.113.9","x","y","GET","/foo?a=1","200","z","123","456","w","https://example.com/","Mozilla/5.0"
```

固定列：时间、IP、忽略、忽略、method、URI、status、忽略、bytes、latency(µs)、忽略、referer、UA。带表头时按列名匹配。

### AWS ELB / ALB / S3

ELB：

```text
2026-12-07T05:55:36.945958Z my-loadbalancer 203.0.113.9:2817 10.0.0.1:80 0.000073 0.001048 0.000057 200 200 0 29 "GET http://www.example.com:80/foo HTTP/1.1" "curl/7.38.0" - -
```

ALB：

```text
http 2026-12-07T05:55:36.945958Z app/my-lb/50dc 203.0.113.9:2817 10.0.0.1:80 0.000 0.001 0.000 200 200 0 57 "GET https://www.example.com:443/foo HTTP/1.1" "curl/7.38.0" ECDHE TLSv1.2 arn "Root=1" "www.example.com" "arn" 0 2026-12-07T05:55:36.000000Z "forward" "-" "-" "10.0.0.1:80" "200" "-" "-" TID
```

S3：

```text
79a5 mybucket [07/Dec/2026:05:55:36 +0000] 203.0.113.9 79a5 3E57 REST.GET.OBJECT key "GET /key HTTP/1.1" 200 - 123 456 45 5 "-" "curl/7.64.1" - - - - - host.example.com TLSv1.2
```

ELB/ALB 会从请求行的完整 URL 提取 host/path。S3 优先使用 `host_header`，没有时用 bucket 名作为站点。

### Squid

```text
1612345678.123 123 203.0.113.9 TCP_MISS/200 456 GET http://www.example.com/foo - DIRECT/93.184.216.34 text/html
```

状态码取 `TCP_MISS/200` 的 `/` 后面部分。

### Caddy JSON

```json
{"level":"info","ts":1765091736.123,"logger":"http.log.access","msg":"handled request","request":{"remote_ip":"10.0.0.1","client_ip":"203.0.113.9","proto":"HTTP/1.1","method":"GET","host":"www.example.com:443","uri":"/foo?a=1","headers":{"User-Agent":["Mozilla/5.0"],"Referer":["https://example.com/"]},"tls":{"proto":"tls1.3"}},"duration":0.012,"size":123,"status":200}
```

`ts` 支持浮点秒或 RFC3339 字符串；`duration` 单位是秒。

### Traefik CLF

```text
203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /foo HTTP/1.1" 200 123 "https://example.com/" "Mozilla/5.0" 1 "www.example.com" "/foo" 12ms
```

### Traefik JSON

```json
{"ClientHost":"203.0.113.9","StartUTC":"2026-12-07T01:43:42Z","RequestHost":"www.example.com","RequestPath":"/","RequestMethod":"GET","DownstreamStatus":200,"DownstreamContentSize":18037,"Duration":31596062,"RequestScheme":"https","RequestProtocol":"HTTP/2.0","request_User-Agent":"GPTBot/1.4","request_Referer":"https://chatgpt.com/"}
```

## 自定义格式

任何包含 `%` 的 `-format` 都会按 GoAccess 风格编译：

```bash
crawlog import -config crawlog.yaml -input access.log \
  -format '%h %^[%d:%t %^] "%r" %s %b "%R" "%u"' \
  -date-format '%d/%b/%Y' \
  -time-format '%H:%M:%S' \
  -tz Asia/Shanghai
```

支持的 specifier：

| 字段 | 含义 |
|---|---|
| `%h` | 客户端 IP |
| `%d` / `%t` / `%x` | 日期 / 时间 / 日期时间 |
| `%r` | 请求行 |
| `%m` / `%U` / `%q` / `%H` | method / path / query / protocol |
| `%s` / `%b` | 状态码 / 响应字节 |
| `%R` / `%u` | Referer / User-Agent |
| `%v` | 虚拟主机 |
| `%e` / `%C` | 忽略（用户 / 缓存状态） |
| `%D` / `%T` / `%L` / `%n` | 微秒 / 秒 / 毫秒 / 纳秒 |
| `%K` / `%k` / `%M` | 忽略（TLS / MIME） |
| `%^` | 忽略一个字段 |
| `%~` | 跳过空白 |
| `~h{, }` | X-Forwarded-For，取第一个合法 IP |

X-Forwarded-For 字段通常用引号包住，例如 `"~h{, }"`；未加引号时字段边界可能不明确。

日期格式支持：`%Y %y %m %d %e %b %B %H %I %M %S %z %Z %f %* %T %F %j %p %a %A`。

如果格式里用 `%^` 忽略了时区（GoAccess 的常见写法），请用 `-tz` / `log_timezone` 指定日志时间所在时区。若格式包含 `%z`，把它放进 `date_format`/`time_format`，解析器会按偏移量处理。

## 压缩

- `.gz` 按 gzip magic 自动解压，扩展名不是必须的。
- zstd 暂未支持。
- 压缩文件仍按 size + mtime 判断是否跳过；修改格式后要加 `--force`/`--update` 才会重读。

## 限制

- 没有 `#Fields:` 的 W3C/CloudFront 需要显式 `-format W3C` / `-format CLOUDFRONT`。
- `VCOMBINED` 与 `COMBINED`、`AWSELB` 与 `AWSALB` 的自动识别是 best-effort；生产环境建议显式指定。
- AWS ELB/ALB/S3 的字段位置按 AWS 官方文档，GoAccess 名称仅作为兼容入口。
- 自定义格式只支持上表 specifier；未知 specifier 会在启动时直接报错。
- 修改 `log_format` 不会重解析已入库事件；用 `crawlog import ... --update` 重读日志。
