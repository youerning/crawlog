package logparse

import (
	"testing"
	"time"

	"github.com/youerning/crawlog/internal/model"
)

func parseOne(t *testing.T, opts Options, lines ...string) *model.RawHit {
	t.Helper()
	if opts.Timezone == "" {
		opts.Timezone = "UTC"
	}
	r, err := NewReader(opts)
	if err != nil {
		t.Fatal(err)
	}
	var hit *model.RawHit
	for i, line := range lines {
		h, err := r.Parse([]byte(line), "test.log", i+1)
		if err == ErrSkip {
			continue
		}
		if err != nil {
			t.Fatalf("line %d: %v", i+1, err)
		}
		hit = h
	}
	if hit == nil {
		t.Fatal("no hit parsed")
	}
	return hit
}

func TestFormats(t *testing.T) {
	tests := []struct {
		name   string
		format string
		opts   Options
		lines  []string
		check  func(*testing.T, *model.RawHit)
	}{
		{
			name:   "traefik json",
			format: FormatTraefikJSON,
			lines:  []string{`{"ClientHost":"203.0.113.9","StartUTC":"2026-12-07T01:43:42.285179123Z","RequestHost":"www.example.com","RequestPath":"/","RequestMethod":"GET","DownstreamStatus":200,"DownstreamContentSize":18037,"Duration":31596062,"RequestScheme":"https","RequestProtocol":"HTTP/2.0","request_User-Agent":"GPTBot/1.4","request_Referer":"https://chatgpt.com/"}`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Host != "www.example.com" || h.Path != "/" || h.UA != "GPTBot/1.4" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 18037 || h.Scheme != "https" {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:  "combined",
			lines: []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /about?x=1 HTTP/1.1" 200 2326 "https://example.com/" "Mozilla/5.0"`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Path != "/about?x=1" || h.Method != "GET" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 2326 || h.Referer != "https://example.com/" || h.UA != "Mozilla/5.0" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.TS.UTC().Format(time.RFC3339) != "2026-12-07T05:55:36Z" {
					t.Fatalf("time = %v", h.TS)
				}
			},
		},
		{
			name:  "combined empty referer",
			lines: []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET / HTTP/1.1" 200 1 "" "Mozilla/5.0"`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.Referer != "" || h.UA != "Mozilla/5.0" {
					t.Fatalf("referer=%q ua=%q", h.Referer, h.UA)
				}
			},
		},
		{
			name:  "common",
			lines: []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET / HTTP/1.1" 200 12`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.UA != "" || h.Referer != "" || h.Status != 200 || h.Bytes != 12 {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:  "vcombined",
			lines: []string{`www.example.com 203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /v HTTP/1.1" 200 5 "-" "-"`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.Host != "www.example.com" || h.Path != "/v" {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:  "vcommon port",
			lines: []string{`www.example.com:443 203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /v HTTP/1.1" 200 5`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.Host != "www.example.com" {
					t.Fatalf("host = %q", h.Host)
				}
			},
		},
		{
			name:   "w3c header",
			format: FormatW3C,
			lines: []string{
				`#Fields: date time s-ip cs-method cs-uri-stem cs-uri-query s-port cs-username c-ip cs(User-Agent) cs(Referer) sc-status sc-substatus sc-win32-status time-taken`,
				`2026-12-07 05:55:36 10.0.0.1 GET /about x=1 443 - 203.0.113.9 Mozilla/5.0+(compatible) https%3A%2F%2Fexample.com%2F 200 0 0 12`,
			},
			check: func(t *testing.T, h *model.RawHit) {
				if h.Path != "/about?x=1" || h.IP != "203.0.113.9" || h.UA != "Mozilla/5.0 (compatible)" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Referer != "https://example.com/" || h.Status != 200 || h.Duration != 12*time.Millisecond {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "cloudfront header",
			format: FormatCloudFront,
			lines: []string{
				"#Fields: date\ttime\tx-edge-location\tsc-bytes\tc-ip\tcs-method\tcs(Host)\tcs-uri-stem\tsc-status\tcs(Referer)\tcs(User-Agent)\tcs-uri-query\tcs(Cookie)\tx-edge-result-type\tx-edge-request-id\tx-host-header\tcs-protocol\tcs-bytes\ttime-taken\tx-forwarded-for\tssl-protocol\tssl-cipher\tx-edge-response-result-type\tcs-protocol-version\tfle-status\tfle-encrypted-fields",
				"2026-12-07\t05:55:36\tLAX1\t123\t203.0.113.9\tGET\twww.example.com\t/foo\t200\thttps%3A%2F%2Fexample.com%2F\tMozilla%2F5.0\ta=1\t-\tHit\tabc\t-\thttps\t45\t0.012\t-\tTLSv1.2\tECDHE\t-\tHTTP/2.0\t-\t-",
			},
			check: func(t *testing.T, h *model.RawHit) {
				if h.Host != "www.example.com" || h.Path != "/foo?a=1" || h.UA != "Mozilla/5.0" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Referer != "https://example.com/" || h.Status != 200 || h.Bytes != 123 || h.Duration != 12*time.Millisecond {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "cloudstorage",
			format: FormatCloudStorage,
			lines:  []string{`"2026-12-07T05:55:36.123456Z","203.0.113.9","x","y","GET","/foo?a=1","200","z","123","456","w","https://example.com/","Mozilla/5.0"`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Path != "/foo?a=1" || h.UA != "Mozilla/5.0" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 123 || h.Duration != 456*time.Microsecond {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "aws elb",
			format: FormatAWSElb,
			lines:  []string{`2026-12-07T05:55:36.945958Z my-loadbalancer 203.0.113.9:2817 10.0.0.1:80 0.000073 0.001048 0.000057 200 200 0 29 "GET http://www.example.com:80/foo HTTP/1.1" "curl/7.38.0" - -`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Host != "www.example.com" || h.Path != "/foo" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 29 || h.UA != "curl/7.38.0" {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "aws alb",
			format: FormatAWSAlb,
			lines:  []string{`http 2026-12-07T05:55:36.945958Z app/my-lb/50dc 203.0.113.9:2817 10.0.0.1:80 0.000 0.001 0.000 200 200 0 57 "GET https://www.example.com:443/foo HTTP/1.1" "curl/7.38.0" ECDHE TLSv1.2 arn "Root=1" "www.example.com" "arn" 0 2026-12-07T05:55:36.000000Z "forward" "-" "-" "10.0.0.1:80" "200" "-" "-" TID`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Host != "www.example.com" || h.Path != "/foo" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 57 || h.UA != "curl/7.38.0" {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "aws s3",
			format: FormatAWSS3,
			lines:  []string{`79a5 mybucket [07/Dec/2026:05:55:36 +0000] 203.0.113.9 79a5 3E57 REST.GET.OBJECT key "GET /key HTTP/1.1" 200 - 123 456 45 5 "-" "curl/7.64.1" - - - - - host.example.com TLSv1.2`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Host != "host.example.com" || h.Path != "/key" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 123 || h.UA != "curl/7.64.1" || h.Duration != 45*time.Millisecond {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "squid",
			format: FormatSquid,
			lines:  []string{`1612345678.123 123 203.0.113.9 TCP_MISS/200 456 GET http://www.example.com/foo - DIRECT/93.184.216.34 text/html`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Host != "www.example.com" || h.Path != "/foo" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 456 || h.Duration != 123*time.Millisecond {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "caddy",
			format: FormatCaddy,
			lines:  []string{`{"level":"info","ts":1765091736.123,"logger":"http.log.access","msg":"handled request","request":{"remote_ip":"10.0.0.1","client_ip":"203.0.113.9","proto":"HTTP/1.1","method":"GET","host":"www.example.com:443","uri":"/foo?a=1","headers":{"User-Agent":["Mozilla/5.0"],"Referer":["https://example.com/"]},"tls":{"proto":"tls1.3"}},"duration":0.012,"size":123,"status":200}`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Host != "www.example.com" || h.Path != "/foo?a=1" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 123 || h.UA != "Mozilla/5.0" || h.Scheme != "https" {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "traefik clf",
			format: FormatTraefikCLF,
			lines:  []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /foo HTTP/1.1" 200 123 "https://example.com/" "Mozilla/5.0" 1 "www.example.com" "/foo" 12ms`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.Host != "www.example.com" || h.Path != "/foo" || h.UA != "Mozilla/5.0" {
					t.Fatalf("unexpected %+v", h)
				}
				if h.Status != 200 || h.Bytes != 123 || h.Duration != 12*time.Millisecond {
					t.Fatalf("unexpected %+v", h)
				}
			},
		},
		{
			name:   "custom xff",
			format: `"~h{, }" %^[%d:%t %^] "%r" %s %b "%R" "%u"`,
			opts:   Options{DateFormat: "%d/%b/%Y", TimeFormat: "%H:%M:%S", Timezone: "UTC"},
			lines:  []string{`"203.0.113.9, 198.51.100.2" - - [07/Dec/2026:13:55:36 +0000] "GET / HTTP/1.1" 200 1 "-" "Mozilla/5.0"`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" {
					t.Fatalf("ip = %q", h.IP)
				}
			},
		},
		{
			name:   "custom",
			format: `%h %^[%d:%t %^] "%r" %s %b "%R" "%u"`,
			opts:   Options{DateFormat: "%d/%b/%Y", TimeFormat: "%H:%M:%S", Timezone: "Asia/Shanghai"},
			lines:  []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /foo?a=1 HTTP/1.1" 200 123 "https://example.com/" "Mozilla/5.0"`},
			check: func(t *testing.T, h *model.RawHit) {
				if h.IP != "203.0.113.9" || h.Path != "/foo?a=1" || h.Status != 200 || h.Bytes != 123 {
					t.Fatalf("unexpected %+v", h)
				}
				if h.TS.UTC().Format(time.RFC3339) != "2026-12-07T05:55:36Z" {
					t.Fatalf("time = %v", h.TS)
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := tc.opts
			opts.Format = tc.format
			hit := parseOne(t, opts, tc.lines...)
			tc.check(t, hit)
		})
	}
}

func TestAutoDetect(t *testing.T) {
	cases := []struct {
		name   string
		lines  []string
		format string
	}{
		{"traefik", []string{`{"ClientHost":"203.0.113.9","StartUTC":"2026-12-07T01:43:42Z","RequestHost":"x","RequestPath":"/","RequestMethod":"GET"}`}, FormatTraefikJSON},
		{"caddy", []string{`{"ts":1765091736.123,"request":{"method":"GET","host":"x","uri":"/"},"status":200,"duration":0.1,"size":1}`}, FormatCaddy},
		{"combined", []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET / HTTP/1.1" 200 1 "-" "Mozilla/5.0"`}, FormatCombined},
		{"w3c", []string{`#Fields: date time c-ip cs-method cs-uri-stem sc-status`, `2026-12-07 05:55:36 203.0.113.9 GET / 200`}, FormatW3C},
		{"cloudfront", []string{
			"#Fields: date\ttime\tx-edge-location\tc-ip\tcs-method\tcs-uri-stem\tsc-status",
			"2026-12-07\t05:55:36\tLAX1\t203.0.113.9\tGET\t/\t200",
		}, FormatCloudFront},
		{"alb", []string{`http 2026-12-07T05:55:36.945958Z app/my-lb/50dc 203.0.113.9:2817 10.0.0.1:80 0.000 0.001 0.000 200 200 0 57 "GET https://www.example.com/foo HTTP/1.1" "curl/7.38.0" ECDHE TLSv1.2 arn "Root=1" "www.example.com" "arn" 0 2026-12-07T05:55:36.000000Z "forward" "-" "-" "10.0.0.1:80" "200" "-" "-" TID`}, FormatAWSAlb},
		{"s3", []string{`79a5 mybucket [07/Dec/2026:05:55:36 +0000] 203.0.113.9 79a5 3E57 REST.GET.OBJECT key "GET /key HTTP/1.1" 200 - 123 456 45 5 "-" "curl/7.64.1" - - - - - host.example.com TLSv1.2`}, FormatAWSS3},
		{"squid", []string{`1612345678.123 123 203.0.113.9 TCP_MISS/200 456 GET http://www.example.com/foo - DIRECT/93.184.216.34 text/html`}, FormatSquid},
		{"cloudstorage", []string{`"2026-12-07T05:55:36.123456Z","203.0.113.9","x","y","GET","/foo","200","z","123","456","w","-","Mozilla/5.0"`}, FormatCloudStorage},
		{"traefikclf", []string{`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /foo HTTP/1.1" 200 123 "https://example.com/" "Mozilla/5.0" 1 "www.example.com" "/foo" 12ms`}, FormatTraefikCLF},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewReader(Options{Timezone: "UTC"})
			if err != nil {
				t.Fatal(err)
			}
			var hit bool
			for i, line := range tc.lines {
				h, err := r.Parse([]byte(line), "test", i+1)
				if err == ErrSkip {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				hit = h != nil
			}
			if !hit {
				t.Fatal("no hit")
			}
			if r.Format() != tc.format {
				t.Fatalf("format = %s, want %s", r.Format(), tc.format)
			}
		})
	}
}
