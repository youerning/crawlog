package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/youerning/crawlog/internal/store"
	"github.com/youerning/crawlog/web"
)

// Render writes a self-contained HTML report. The SPA reads
// window.__CRAWLOG_DATA__ instead of calling the API.
func Render(snap *store.Snapshot, out string) error {
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	html, err := web.Dist.ReadFile("dist/index.html")
	if err != nil {
		return fmt.Errorf("read embedded dashboard: %w", err)
	}
	inject := []byte("<script>window.__CRAWLOG_DATA__=" + string(data) + ";</script></head>")
	html = bytes.Replace(html, []byte("</head>"), inject, 1)
	if err := os.WriteFile(out, html, 0o644); err != nil {
		return err
	}
	return nil
}
