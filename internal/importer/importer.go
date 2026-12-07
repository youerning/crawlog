package importer

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/youerning/crawlog/internal/logparse"
	"github.com/youerning/crawlog/internal/model"
	"github.com/youerning/crawlog/internal/pipeline"
	"github.com/youerning/crawlog/internal/store"
)

type Stats struct {
	Files    int
	Lines    int
	BadLines int
	Inserted int
	Skipped  int
}

// Expand turns globs into concrete paths. "-" means stdin.
func Expand(patterns []string) ([]string, error) {
	var out []string
	for _, p := range patterns {
		if p == "-" {
			out = append(out, p)
			continue
		}
		if strings.ContainsAny(p, "*?[") {
			m, err := filepath.Glob(p)
			if err != nil {
				return nil, err
			}
			if len(m) == 0 {
				return nil, fmt.Errorf("no files match %q", p)
			}
			out = append(out, m...)
		} else {
			out = append(out, p)
		}
	}
	return out, nil
}

// Run imports files into the store. Files whose size and mtime are unchanged
// are skipped unless force is set. Duplicate lines are ignored by the unique
// dedupe key, so re-importing is safe.
func Run(st *store.Store, en *pipeline.Enricher, paths []string, siteOverride string, logOpts logparse.Options, force, update, verbose bool) (Stats, error) {
	var total Stats
	for _, path := range paths {
		if path == "-" {
			r, closeFn, err := openLog(os.Stdin)
			if err != nil {
				return total, err
			}
			s, err := importReader(st, en, r, "-", siteOverride, logOpts, update, verbose)
			closeFn()
			merge(&total, s)
			if err != nil {
				return total, err
			}
			total.Files++
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			return total, err
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return total, err
		}
		if !force && !update {
			if state, ok, err := st.FileState(path); err == nil && ok &&
				state.Size == info.Size() && state.MTime.Equal(info.ModTime()) {
				f.Close()
				if verbose {
					fmt.Printf("  skip %s (unchanged)\n", path)
				}
				continue
			}
		}
		r, closeFn, err := openLog(f)
		if err != nil {
			f.Close()
			return total, err
		}
		s, err := importReader(st, en, r, path, siteOverride, logOpts, update, verbose)
		closeFn()
		f.Close()
		merge(&total, s)
		if err != nil {
			return total, err
		}
		if err := st.MarkFile(path, info.Size(), info.ModTime(), s.Lines, s.Inserted, s.Skipped); err != nil {
			return total, err
		}
		total.Files++
	}
	return total, nil
}

// openLog transparently decompresses gzip streams. File state and dedupe keys
// still use the compressed file's size/mtime, which is what changes on rotate.
func openLog(r io.Reader) (io.Reader, func() error, error) {
	br := bufio.NewReaderSize(r, 64*1024)
	magic, err := br.Peek(2)
	if err == nil && len(magic) == 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		gz, gerr := gzip.NewReader(br)
		if gerr != nil {
			return nil, nil, gerr
		}
		return gz, gz.Close, nil
	}
	if err != nil && err != io.EOF && err != bufio.ErrBufferFull {
		return nil, nil, err
	}
	return br, func() error { return nil }, nil
}

func importReader(st *store.Store, en *pipeline.Enricher, r io.Reader, name, siteOverride string, logOpts logparse.Options, update, verbose bool) (Stats, error) {
	var s Stats
	lp, err := logparse.NewReader(logOpts)
	if err != nil {
		return s, err
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	sc.Split(logparse.SplitLog)
	batch := make([]model.Event, 0, 1000)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		var n int
		var err error
		if update {
			n, err = st.UpsertEvents(batch)
		} else {
			n, err = st.InsertEvents(batch)
		}
		if err != nil {
			return err
		}
		s.Inserted += n
		s.Skipped += len(batch) - n
		batch = batch[:0]
		return nil
	}
	lineNo := 0
	formatPrinted := false
	for sc.Scan() {
		lineNo++
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		hit, err := lp.Parse(line, name, lineNo)
		if err == logparse.ErrSkip {
			continue
		}
		s.Lines++
		if err != nil {
			s.BadLines++
			if verbose && s.BadLines <= 3 {
				fmt.Printf("  bad line %d in %s: %v\n", lineNo, name, err)
			}
			continue
		}
		if verbose && !formatPrinted {
			fmt.Printf("  %s: format %s\n", name, lp.Format())
			formatPrinted = true
		}
		batch = append(batch, en.Build(hit, siteOverride))
		if len(batch) >= 1000 {
			if err := flush(); err != nil {
				return s, err
			}
		}
	}
	if err := sc.Err(); err != nil {
		return s, err
	}
	if err := flush(); err != nil {
		return s, err
	}
	return s, nil
}

func merge(dst *Stats, src Stats) {
	dst.Lines += src.Lines
	dst.BadLines += src.BadLines
	dst.Inserted += src.Inserted
	dst.Skipped += src.Skipped
}
