// Package api is Kestrel's HTTP API and web UI server.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cbik6/kestrel/server/internal/config"
	"github.com/cbik6/kestrel/server/internal/indexer"
	"github.com/cbik6/kestrel/server/internal/jobs"
	"github.com/cbik6/kestrel/server/internal/library"
	"github.com/cbik6/kestrel/server/internal/ml"
	"github.com/cbik6/kestrel/server/internal/thumbs"
)

// Deps are the services the API needs.
type Deps struct {
	Config  config.Config
	Pool    *pgxpool.Pool
	Library *library.Library
	Thumbs  *thumbs.Service
	ML      *ml.Client // nil when ML is off
	Indexer *indexer.Indexer
	Queue   *jobs.Queue
	Web     fs.FS // built web UI; nil if it wasn't built
}

// Server serves the API and the web UI.
type Server struct {
	Deps
	sessions *sessionCache
}

// New creates a Server.
func New(d Deps) *Server {
	return &Server{Deps: d, sessions: newSessionCache()}
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", s.health)
		r.Get("/auth/status", s.authStatus)
		r.Post("/auth/setup", s.setup)
		r.Post("/auth/login", s.login)
		r.Post("/auth/logout", s.logout)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/files", s.listFiles)
			r.Get("/files/raw", s.rawFile)
			r.Get("/files/thumb", s.thumbnail)
			r.Get("/search", s.search)
			r.Get("/stats", s.stats)

			r.Group(func(r chi.Router) {
				r.Use(s.requireWritable)
				r.Post("/files/mkdir", s.mkdir)
				r.Post("/files/rename", s.rename)
				r.Post("/files/upload", s.upload)
				r.Delete("/files", s.deleteFile)
			})

			r.With(s.requireAdmin).Post("/index/rescan", s.rescan)
		})
	})

	r.With(middleware.Compress(5)).Handle("/*", s.webHandler())

	// Reject cross-site browser requests that change state (CSRF).
	return http.NewCrossOriginProtection().Handler(r)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.Pool.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeFSError maps filesystem errors to HTTP status codes.
func writeFSError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, fs.ErrExist):
		writeError(w, http.StatusConflict, "already exists")
	case errors.Is(err, fs.ErrPermission):
		writeError(w, http.StatusForbidden, "permission denied")
	case errors.Is(err, library.ErrNotDir):
		writeError(w, http.StatusBadRequest, "not a folder")
	case errors.Is(err, library.ErrInvalidPath):
		writeError(w, http.StatusBadRequest, "invalid path")
	default:
		slog.Error("filesystem error", "err", err)
		writeError(w, http.StatusInternalServerError, "filesystem error")
	}
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// queryPath reads and cleans a path from the query string.
func queryPath(r *http.Request, key string) (string, error) {
	return library.Clean(r.URL.Query().Get(key))
}
