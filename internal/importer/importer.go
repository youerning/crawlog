package importer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/crawlog/crawlog/internal/logparse"
	"github.com/crawlog/crawlog/internal/model"
	"github.com/crawlog/crawlog/internal/pipeline"
	"github.com/crawlog/crawlog/internal/store"
)

type Stats struct {
	Files        int
	SkippedFiles int
	Lines        int
	BadLines     int
	Inserted     int
	Skipped      int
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
func Run(st *store.Store, en *pipeline.Enricher, paths []string, siteOverride string, force, update, verbose bool) (Stats, error) {
	var total Stats
	for _, path := range paths {
		if path == "-" {
			s, err := importReader(st, en, os.Stdin, "-", siteOverride, update, verbose)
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
				total.SkippedFiles++
				if verbose {
					fmt.Printf("  skip %s (unchanged)\n", path)
				}
				continue
			}
		}
		s, err := importReader(st, en, f, path, siteOverride, update, verbose)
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

func importReader(st *store.Store, en *pipeline.Enricher, r *os.File, name, siteOverride string, update, verbose bool) (Stats, error) {
	var s Stats
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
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
	for sc.Scan() {
		lineNo++
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		s.Lines++
		raw, err := logparse.Parse(line, name, lineNo)
		if err != nil {
			s.BadLines++
			if verbose && s.BadLines <= 3 {
				fmt.Printf("  bad line %d in %s: %v\n", lineNo, name, err)
			}
			continue
		}
		batch = append(batch, en.Build(raw, siteOverride))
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
