package importer

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenLogGzip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access.log.gz")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte("203.0.113.9 - - [07/Dec/2026:13:55:36 +0800] \"GET / HTTP/1.1\" 200 1 \"-\" \"Mozilla/5.0\"\n")); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, closeFn, err := openLog(f)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("203.0.113.9")) {
		t.Fatalf("decompressed data = %q", data)
	}
}
