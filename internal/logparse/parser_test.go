package logparse

import (
	"bufio"
	"strings"
	"testing"
)

func TestParseTraefik(t *testing.T) {
	line := []byte(`{"ClientHost":"203.0.113.9","StartUTC":"2026-12-07T01:43:42.285179123Z","RequestHost":"www.example.com","RequestPath":"/","RequestMethod":"GET","DownstreamStatus":200,"DownstreamContentSize":18037,"Duration":31596062,"RequestScheme":"https","RequestProtocol":"HTTP/2.0","request_User-Agent":"GPTBot/1.4","request_Referer":"https://chatgpt.com/"}`)
	h, err := Parse(line, "test.log", 1)
	if err != nil {
		t.Fatal(err)
	}
	if h.IP != "203.0.113.9" || h.Host != "www.example.com" || h.Path != "/" || h.UA != "GPTBot/1.4" {
		t.Fatalf("unexpected hit: %+v", h)
	}
	if h.Referer != "https://chatgpt.com/" || h.Status != 200 || h.Bytes != 18037 {
		t.Fatalf("unexpected hit: %+v", h)
	}
	if h.TS.Year() != 2026 || h.TS.Month() != 12 {
		t.Fatalf("unexpected time: %v", h.TS)
	}
}

func TestParseNginx(t *testing.T) {
	line := []byte(`203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] "GET /about HTTP/1.1" 200 2326 "https://example.com/" "Mozilla/5.0"`)
	h, err := Parse(line, "nginx.log", 2)
	if err != nil {
		t.Fatal(err)
	}
	if h.Path != "/about" || h.Status != 200 || h.Bytes != 2326 || h.Referer != "https://example.com/" {
		t.Fatalf("unexpected hit: %+v", h)
	}
}

func TestSplitLogHandlesNULPadding(t *testing.T) {
	data := []byte("{\"a\":1}\x00\x00\n{\"a\":2}\n")
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	sc.Split(SplitLog)
	var got []string
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" {
			got = append(got, s)
		}
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 tokens, got %d: %q", len(got), got)
	}
}
