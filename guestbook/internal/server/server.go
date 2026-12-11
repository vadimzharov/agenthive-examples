// Package server is the guestbook's HTTP API and page.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/vadimzharov/agenthive-examples/guestbook/internal/store"
)

const defaultLimit = 20

// Server serves the guestbook.
type Server struct {
	store store.Store
	page  fs.FS
	log   *slog.Logger
}

// New returns a Server backed by s. page holds index.html.
func New(s store.Store, page fs.FS, log *slog.Logger) *Server {
	return &Server{store: s, page: page, log: log}
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)
	mux.HandleFunc("GET /api/entries", s.listEntries)
	mux.HandleFunc("POST /api/entries", s.addEntry)
	mux.HandleFunc("DELETE /api/entries/{id}", s.deleteEntry)
	mux.Handle("GET /", http.FileServerFS(s.page))
	return mux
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
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) deleteEntry(w http.ResponseWriter, r *http.Request) {
	idText := r.PathValue("id")
	if idText == "" {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}
	for _, c := range idText {
		if c < '0' || c > '9' {
			writeError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}
	}
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}
	if err := s.store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "entry not found")
			return
		}
		s.log.Error("delete entry", "err", err)
		writeError(w, http.StatusInternalServerError, "could not delete entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
