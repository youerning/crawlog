package server

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/youerning/crawlog/internal/config"
	"github.com/youerning/crawlog/internal/store"
	"github.com/youerning/crawlog/web"
)

type Server struct {
	st  *store.Store
	cfg *config.Config
}

func New(st *store.Store, cfg *config.Config) *Server {
	return &Server{st: st, cfg: cfg}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/snapshot", s.snapshot)
	mux.HandleFunc("/", s.index)
	return logRequests(mux)
}

func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.Filter{
		Site: q.Get("site"),
		From: q.Get("from"),
		To:   q.Get("to"),
		Days: 30,
	}
	if q.Get("range") == "all" {
		f.Days = 0
	}
	if d, err := strconv.Atoi(q.Get("days")); err == nil && d > 0 {
		f.Days = d
	}
	snap, err := s.st.Snapshot(f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(snap)
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		sub, err := fs.Sub(web.Dist, "dist")
		if err == nil {
			http.FileServer(http.FS(sub)).ServeHTTP(w, r)
			return
		}
	}
	data, err := web.Dist.ReadFile("dist/index.html")
	if err != nil {
		http.Error(w, "dashboard not built", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s", r.Method, r.URL.Path)
		}
	})
}
