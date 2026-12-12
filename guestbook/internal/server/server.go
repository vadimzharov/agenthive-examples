// Package server is the guestbook's HTTP API and page.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vadimzharov/agenthive-examples/guestbook/internal/store"
)

const defaultLimit = 20

// Server serves the guestbook.
type Server struct {
	store          store.Store
	page           fs.FS
	log            *slog.Logger
	metricsMu      sync.Mutex
	requests       map[requestMetric]uint64
	entriesCreated uint64
}

type requestMetric struct {
	route, method string
	code          int
}

// New returns a Server backed by s. page holds index.html.
func New(s store.Store, page fs.FS, log *slog.Logger) *Server {
	return &Server{store: s, page: page, log: log, requests: make(map[requestMetric]uint64)}
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)
	mux.HandleFunc("GET /api/entries", s.listEntries)
	mux.HandleFunc("POST /api/entries", s.addEntry)
	mux.HandleFunc("GET /metrics", s.metrics)
	mux.Handle("GET /", http.FileServerFS(s.page))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &statusWriter{ResponseWriter: w}
		mux.ServeHTTP(rw, r)
		route := r.Pattern
		if _, path, ok := strings.Cut(route, " "); ok {
			route = path
		}
		if route == "" {
			route = "unmatched"
		}
		s.metricsMu.Lock()
		s.requests[requestMetric{route: route, method: r.Method, code: rw.status}]++
		s.metricsMu.Unlock()
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	s.metricsMu.Lock()
	defer s.metricsMu.Unlock()
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "# TYPE guestbook_http_requests_total counter\n")
	keys := make([]requestMetric, 0, len(s.requests))
	for key := range s.requests {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.route != b.route {
			return a.route < b.route
		}
		if a.method != b.method {
			return a.method < b.method
		}
		return a.code < b.code
	})
	for _, key := range keys {
		_, _ = fmt.Fprintf(w, "guestbook_http_requests_total{route=%q,method=%q,code=%q} %d\n", key.route, key.method, strconv.Itoa(key.code), s.requests[key])
	}
	_, _ = io.WriteString(w, "# TYPE guestbook_entries_created_total counter\n")
	_, _ = fmt.Fprintf(w, "guestbook_entries_created_total %d\n", s.entriesCreated)
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "store unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) listEntries(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		limit = n
	}
	entries, err := s.store.List(r.Context(), limit)
	if err != nil {
		s.log.Error("list entries", "err", err)
		writeError(w, http.StatusInternalServerError, "could not list entries")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

type addRequest struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (s *Server) addEntry(w http.ResponseWriter, r *http.Request) {
	var req addRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Message = strings.TrimSpace(req.Message)
	if req.Name == "" || req.Message == "" {
		writeError(w, http.StatusBadRequest, "name and message are required")
		return
	}
	e, err := s.store.Add(r.Context(), store.Entry{Name: req.Name, Message: req.Message})
	if err != nil {
		s.log.Error("add entry", "err", err)
		writeError(w, http.StatusInternalServerError, "could not store entry")
		return
	}
	s.metricsMu.Lock()
	s.entriesCreated++
	s.metricsMu.Unlock()
	writeJSON(w, http.StatusCreated, e)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
