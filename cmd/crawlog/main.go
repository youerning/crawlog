package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/youerning/crawlog/internal/classify"
	"github.com/youerning/crawlog/internal/config"
	"github.com/youerning/crawlog/internal/importer"
	"github.com/youerning/crawlog/internal/logparse"
	"github.com/youerning/crawlog/internal/pipeline"
	"github.com/youerning/crawlog/internal/reclassify"
	"github.com/youerning/crawlog/internal/report"
	"github.com/youerning/crawlog/internal/server"
	"github.com/youerning/crawlog/internal/store"
	"github.com/youerning/crawlog/internal/verify"
)

var version = "0.1.2"

func main() {
	log.SetFlags(log.LstdFlags)
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "scan":
		cmdScan(os.Args[2:])
	case "import":
		cmdImport(os.Args[2:])
	case "serve":
		cmdServe(os.Args[2:])
	case "prune":
		cmdPrune(os.Args[2:])
	case "reclassify":
		cmdReclassify(os.Args[2:])
	case "rules":
		cmdRules(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println("crawlog", version)
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `crawlog %s — AI crawler & visitor analytics from access logs

Usage:
  crawlog scan   -config crawlog.yaml -input 'access.*.log' -out report.html [-format auto|COMBINED|W3C|CADDY|...]
  crawlog import -config crawlog.yaml -input 'access.*.log' [--update] [--prune] [-format ...]
  crawlog serve  -config crawlog.yaml [-listen 127.0.0.1:8080]
  crawlog prune  -config crawlog.yaml
  crawlog reclassify -config crawlog.yaml
  crawlog rules  update -config crawlog.yaml [-out dir]
  crawlog rules  status -config crawlog.yaml
  crawlog version

Inputs may be files, globs, or "-" for stdin.
`, version)
}

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func loadAll(cfgPath string) (*config.Config, *store.Store, *classify.RuleSet, *pipeline.Enricher, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	salt := cfg.Privacy.HashSalt
	if salt == "" {
		salt, err = st.Salt()
		if err != nil {
			st.Close()
			return nil, nil, nil, nil, err
		}
	}
	rules, err := classify.Load(cfg.ExtraRules...)
	if err != nil {
		st.Close()
		return nil, nil, nil, nil, err
	}
	if err := st.SetMeta("rules_version", rules.Version); err != nil {
		st.Close()
		return nil, nil, nil, nil, err
	}
	en := pipeline.New(cfg, rules, salt)
	return cfg, st, rules, en, nil
}

func formatDBRange(min, max string, events int64, dbPath string) string {
	if events == 0 || min == "" {
		return fmt.Sprintf("no events · %s", dbPath)
	}
	return fmt.Sprintf("%s → %s · %d events · %s", min, max, events, dbPath)
}

func logOptions(cfg *config.Config, format, dateFormat, timeFormat, datetimeFormat, tz string) logparse.Options {
	opts := logparse.Options{
		Format:         cfg.LogFormat,
		DateFormat:     cfg.DateFormat,
		TimeFormat:     cfg.TimeFormat,
		DatetimeFormat: cfg.DatetimeFormat,
		Timezone:       cfg.LogTimezone,
	}
	if format != "" {
		opts.Format = format
	}
	if dateFormat != "" {
		opts.DateFormat = dateFormat
	}
	if timeFormat != "" {
		opts.TimeFormat = timeFormat
	}
	if datetimeFormat != "" {
		opts.DatetimeFormat = datetimeFormat
	}
	if tz != "" {
		opts.Timezone = tz
	}
	return opts
}

func cmdImport(args []string) {
	fs := flag.NewFlagSet("import", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	var inputs multiFlag
	fs.Var(&inputs, "input", "log file, glob, or - for stdin (repeatable)")
	site := fs.String("site", "", "site name for formats without a Host field (nginx)")
	format := fs.String("format", "", "log format: auto, COMBINED, W3C, CADDY, AWSALB, or a custom % format")
	dateFormat := fs.String("date-format", "", "strftime date format for custom logs")
	timeFormat := fs.String("time-format", "", "strftime time format for custom logs")
	datetimeFormat := fs.String("datetime-format", "", "strftime datetime format for custom logs")
	tz := fs.String("tz", "", "timezone of log timestamps (default UTC)")
	force := fs.Bool("force", false, "re-import unchanged files")
	update := fs.Bool("update", false, "update existing events (refresh classification/verification)")
	prune := fs.Bool("prune", false, "apply retention after import")
	verbose := fs.Bool("verbose", false, "verbose output")
	fs.Parse(args)
	if len(inputs) == 0 {
		inputs = fs.Args()
	}
	if len(inputs) == 0 {
		fmt.Fprintln(os.Stderr, "crawlog: at least one -input is required")
		os.Exit(2)
	}

	cfg, st, rules, en, err := loadAll(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	paths, err := importer.Expand(inputs)
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	opts := logOptions(cfg, *format, *dateFormat, *timeFormat, *datetimeFormat, *tz)
	stats, err := importer.Run(st, en, paths, *site, opts, *force, *update, *verbose)
	if err != nil {
		log.Fatal(err)
	}
	if err := st.RebuildSessions(); err != nil {
		log.Fatal(err)
	}
	if err := st.RebuildRollups(); err != nil {
		log.Fatal(err)
	}
	if *prune {
		n, err := st.Prune(cfg.Retention.RawDays, cfg.Retention.NoiseDays)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("pruned %d rows\n", n)
	}

	skippedFiles := len(paths) - stats.Files
	verb := "inserted"
	if *update {
		verb = "upserted"
	}
	switch {
	case stats.Files == 0:
		fmt.Printf("imported 0 files: all inputs unchanged (size + mtime)\n")
	case *update:
		fmt.Printf("imported %d files: %d lines, %d bad, %d %s (rules %s, %.1fs)\n",
			stats.Files, stats.Lines, stats.BadLines, stats.Inserted, verb, rules.Version, time.Since(start).Seconds())
	default:
		fmt.Printf("imported %d files: %d lines, %d bad, %d %s, %d duplicates (rules %s, %.1fs)\n",
			stats.Files, stats.Lines, stats.BadLines, stats.Inserted, verb, stats.Skipped, rules.Version, time.Since(start).Seconds())
	}
	if skippedFiles > 0 && stats.Files > 0 {
		fmt.Printf("%d input file(s) were unchanged and skipped; use --force or --update to re-read them.\n", skippedFiles)
	}

	if db, err := st.DBStats(); err == nil {
		fmt.Printf("database: %s\n", formatDBRange(db.MinDay, db.MaxDay, db.Events, cfg.DBPath()))
	}
	if stats.Files == 0 || (!*update && stats.Inserted == 0) {
		fmt.Println("hint: the database was not changed; use a separate data_dir in the config for an isolated report.")
	}
}

func cmdScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	var inputs multiFlag
	fs.Var(&inputs, "input", "log file, glob, or - for stdin (repeatable)")
	out := fs.String("out", "report.html", "output HTML report")
	site := fs.String("site", "", "site name for formats without a Host field")
	format := fs.String("format", "", "log format: auto, COMBINED, W3C, CADDY, AWSALB, or a custom % format")
	dateFormat := fs.String("date-format", "", "strftime date format for custom logs")
	timeFormat := fs.String("time-format", "", "strftime time format for custom logs")
	datetimeFormat := fs.String("datetime-format", "", "strftime datetime format for custom logs")
	tz := fs.String("tz", "", "timezone of log timestamps (default UTC)")
	days := fs.Int("days", 0, "days to include (0 = all)")
	force := fs.Bool("force", false, "re-read unchanged files")
	update := fs.Bool("update", false, "update existing events (refresh classification/verification)")
	verbose := fs.Bool("verbose", false, "verbose output")
	fs.Parse(args)
	if len(inputs) == 0 {
		inputs = fs.Args()
	}
	if len(inputs) == 0 {
		fmt.Fprintln(os.Stderr, "crawlog: at least one -input is required")
		os.Exit(2)
	}

	cfg, st, rules, en, err := loadAll(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	paths, err := importer.Expand(inputs)
	if err != nil {
		log.Fatal(err)
	}
	opts := logOptions(cfg, *format, *dateFormat, *timeFormat, *datetimeFormat, *tz)
	stats, err := importer.Run(st, en, paths, *site, opts, *force, *update, *verbose)
	if err != nil {
		log.Fatal(err)
	}
	if err := st.RebuildSessions(); err != nil {
		log.Fatal(err)
	}
	if err := st.RebuildRollups(); err != nil {
		log.Fatal(err)
	}
	snap, err := st.Snapshot(store.Filter{Days: *days})
	if err != nil {
		log.Fatal(err)
	}
	if err := report.Render(snap, *out); err != nil {
		log.Fatal(err)
	}

	skippedFiles := len(paths) - stats.Files
	verb := "inserted"
	if *update {
		verb = "upserted"
	}
	switch {
	case stats.Files == 0:
		fmt.Printf("scanned 0 files: all inputs unchanged (size + mtime)\n")
	case *update:
		fmt.Printf("scanned %d files: %d lines, %d bad, %d %s (rules %s)\n",
			stats.Files, stats.Lines, stats.BadLines, stats.Inserted, verb, rules.Version)
	case stats.Inserted == 0:
		fmt.Printf("scanned %d files: %d lines, %d bad, 0 new events, %d duplicates (rules %s)\n",
			stats.Files, stats.Lines, stats.BadLines, stats.Skipped, rules.Version)
	default:
		fmt.Printf("scanned %d files: %d lines, %d bad, %d %s, %d duplicates (rules %s)\n",
			stats.Files, stats.Lines, stats.BadLines, stats.Inserted, verb, stats.Skipped, rules.Version)
	}
	if skippedFiles > 0 && stats.Files > 0 {
		fmt.Printf("%d input file(s) were unchanged and skipped; use --force to re-read them.\n", skippedFiles)
	}

	dbRange := formatDBRange(snap.Meta.MinDay, snap.Meta.MaxDay, snap.Meta.TotalEvents, cfg.DBPath())
	fmt.Printf("database: %s\n", dbRange)
	if stats.Files == 0 || (!*update && stats.Inserted == 0) {
		fmt.Println("hint: use --force to re-read the files, or set a separate data_dir in the config for an isolated report.")
	}
	fmt.Printf("report: %s\n", *out)
}

func cmdServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	listen := fs.String("listen", "", "listen address (default from config)")
	fs.Parse(args)

	cfg, st, _, _, err := loadAll(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	addr := *listen
	if addr == "" {
		addr = cfg.Listen
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           server.New(st, cfg).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("crawlog %s listening on http://%s\n", version, addr)
	log.Fatal(srv.ListenAndServe())
}

func cmdPrune(args []string) {
	fs := flag.NewFlagSet("prune", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	fs.Parse(args)
	cfg, st, _, _, err := loadAll(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	n, err := st.Prune(cfg.Retention.RawDays, cfg.Retention.NoiseDays)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("pruned %d rows (raw=%dd, noise=%dd)\n", n, cfg.Retention.RawDays, cfg.Retention.NoiseDays)
}

func cmdReclassify(args []string) {
	fs := flag.NewFlagSet("reclassify", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	fs.Parse(args)
	cfg, st, rules, _, err := loadAll(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	noise := classify.NewNoiseMatcher(cfg.Noise.UAs, cfg.Noise.Paths)
	n, err := reclassify.Run(st, rules, noise)
	if err != nil {
		log.Fatal(err)
	}
	if err := st.RebuildSessions(); err != nil {
		log.Fatal(err)
	}
	if err := st.RebuildRollups(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("reclassified %d events with rules %s\n", n, rules.Version)
}

func cmdRules(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: crawlog rules update|status -config crawlog.yaml")
		os.Exit(2)
	}
	switch args[0] {
	case "update":
		cmdRulesUpdate(args[1:])
	case "status":
		cmdRulesStatus(args[1:])
	default:
		fmt.Fprintln(os.Stderr, "usage: crawlog rules update|status -config crawlog.yaml")
		os.Exit(2)
	}
}

func cmdRulesUpdate(args []string) {
	fs := flag.NewFlagSet("rules update", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	outDir := fs.String("out", "", "output directory (default <data_dir>/ipranges)")
	fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	dir := *outDir
	if dir == "" {
		dir = cfg.Verify.SnapshotDir
	}
	fmt.Printf("fetching IP range snapshots into %s\n", dir)
	if err := verify.Update(dir, func(format string, a ...any) {
		fmt.Printf(format, a...)
	}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("done. run 'crawlog import -input ... --update' to re-verify existing events;")
	fmt.Println("use 'crawlog reclassify' to apply rule changes to stored events.")
}

func cmdRulesStatus(args []string) {
	fs := flag.NewFlagSet("rules status", flag.ExitOnError)
	cfgPath := fs.String("config", "crawlog.yaml", "config file")
	fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "PROVIDER\tEMBEDDED\tLOCAL\tPREFIXES")
	for _, st := range verify.Status(cfg.Verify.SnapshotDir) {
		effective := st.EmbeddedCount
		if st.LocalCount > 0 {
			effective = st.LocalCount
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\n", st.Key,
			snapshotCell(st.EmbeddedUpdatedAt, st.EmbeddedCount),
			snapshotCell(st.LocalUpdatedAt, st.LocalCount), effective)
	}
	w.Flush()
	fmt.Printf("\nlocal snapshots: %s\n", cfg.Verify.SnapshotDir)
	fmt.Println("embedded snapshots are used only when the local file is missing or has no valid prefixes.")
}

func snapshotCell(updatedAt string, count int) string {
	if count == 0 {
		return "—"
	}
	if updatedAt == "" {
		return fmt.Sprintf("? (%d)", count)
	}
	t, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return fmt.Sprintf("%s (%d)", updatedAt, count)
	}
	return fmt.Sprintf("%s (%d)", t.UTC().Format("2006-01-02 15:04"), count)
}
