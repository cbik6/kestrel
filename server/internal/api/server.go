// Package api is Kestrel's HTTP API and web UI server.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"syscall"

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
	r.Use(middleware.RequestID, middleware.Logger, recoverer, middleware.GetHead)

	r.Route("/api", func(r chi.Router) {
		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, http.StatusNotFound, "not found")
		})
		r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		})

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
			r.Get("/recent", s.recent)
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
	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusForbidden, "cross-site request blocked")
	}))
	return csrf.Handler(r)
}

// recoverer turns a panic in a handler into a JSON 500 response.
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			slog.Error("panic", "method", r.Method, "path", r.URL.Path, "err", v, "stack", string(debug.Stack()))
			writeError(w, http.StatusInternalServerError, "internal error")
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.Pool.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// writeJSON encodes v before it writes anything, so a value that can't be
// encoded becomes an error response, not a 200 with half a body.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("encode response", "err", err)
		status, body = http.StatusInternalServerError, []byte(`{"error":"internal error"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeFSError maps filesystem errors to HTTP status codes.
func writeFSError(w http.ResponseWriter, err error) {
	status, msg := fsError(err)
	writeError(w, status, msg)
}

// fsError returns the HTTP status and message for a filesystem error.
func fsError(err error) (int, string) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return http.StatusNotFound, "not found"
	case errors.Is(err, fs.ErrExist):
		return http.StatusConflict, "already exists"
	case errors.Is(err, syscall.EROFS):
		return http.StatusForbidden, "the library is read-only"
	case errors.Is(err, fs.ErrPermission):
		return http.StatusForbidden, "permission denied"
	case errors.Is(err, library.ErrNotDir):
		return http.StatusBadRequest, "not a folder"
	case errors.Is(err, library.ErrInvalidPath):
		return http.StatusBadRequest, "invalid path"
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		return http.StatusInsufficientStorage, "Not enough free space on the server"
	case errors.Is(err, syscall.ENOTDIR):
		return http.StatusBadRequest, "part of that path is a file, not a folder"
	case errors.Is(err, syscall.EISDIR):
		return http.StatusBadRequest, "that is a folder"
	case errors.Is(err, syscall.EXDEV):
		return http.StatusBadRequest, "can't move between different disks"
	case errors.Is(err, syscall.ENAMETOOLONG):
		return http.StatusBadRequest, "the name is too long"
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge,
			fmt.Sprintf("the upload is larger than the limit of %d MB", tooLarge.Limit>>20)
	// os.Root refuses paths that leave the library through a symlink; the
	// error it returns isn't exported.
	case strings.Contains(err.Error(), "path escapes"):
		return http.StatusForbidden, "that path leads outside the library"
	}
	slog.Error("filesystem error", "err", err)
	return http.StatusInternalServerError, "filesystem error"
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
