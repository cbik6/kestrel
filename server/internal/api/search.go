package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cbik6/kestrel/server/internal/indexer"
	"github.com/cbik6/kestrel/server/internal/library"
	"github.com/cbik6/kestrel/server/internal/ml"
)

const (
	nameSearchLimit  = 200
	smartSearchLimit = 100
)

// search finds files by name (mode=name, the default) or by what's in them
// (mode=smart, using CLIP embeddings from the ML service).
func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []library.Entry{}})
		return
	}
	ctx := r.Context()

	var rows pgx.Rows
	var err error
	switch r.URL.Query().Get("mode") {
	case "", "name":
		rows, err = s.Pool.Query(ctx, `
			SELECT path, is_dir, size, mtime FROM files
			WHERE name ILIKE $1
			ORDER BY is_dir DESC, name
			LIMIT $2`, "%"+library.EscapeLike(q)+"%", nameSearchLimit)
	case "smart":
		if !s.ML.Enabled() {
			writeError(w, http.StatusBadRequest, "smart search needs the ML service (set KESTREL_ML_URL)")
			return
		}
		emb, embErr := s.ML.EmbedText(ctx, q)
		if embErr != nil {
			slog.Warn("embed search text", "err", embErr)
			writeError(w, http.StatusServiceUnavailable, "the ML service is unavailable")
			return
		}
		rows, err = s.Pool.Query(ctx, `
			SELECT f.path, f.is_dir, f.size, f.mtime
			FROM file_embeddings e JOIN files f ON f.id = e.file_id
			ORDER BY e.embedding <=> $1::text::vector
			LIMIT $2`, ml.VectorLiteral(emb.Vector), smartSearchLimit)
	default:
		writeError(w, http.StatusBadRequest, "mode must be name or smart")
		return
	}
	if err != nil {
		slog.Error("search", "err", err)
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	defer rows.Close()

	entries := []library.Entry{}
	for rows.Next() {
		var (
			p     string
			isDir bool
			size  int64
			mtime time.Time
		)
		if err := rows.Scan(&p, &isDir, &size, &mtime); err != nil {
			slog.Error("search scan", "err", err)
			writeError(w, http.StatusInternalServerError, "search failed")
			return
		}
		entries = append(entries, library.NewEntry(p, isDir, size, mtime))
	}
	if err := rows.Err(); err != nil {
		slog.Error("search rows", "err", err)
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	var files, folders, embedded, pendingThumbs, pendingEmbeds int64
	err := s.Pool.QueryRow(r.Context(), `
		SELECT
			(SELECT count(*) FROM files WHERE NOT is_dir),
			(SELECT count(*) FROM files WHERE is_dir),
			(SELECT count(*) FROM file_embeddings),
			(SELECT count(*) FROM jobs WHERE kind = 'thumb'),
			(SELECT count(*) FROM jobs WHERE kind = 'embed')`,
	).Scan(&files, &folders, &embedded, &pendingThumbs, &pendingEmbeds)
	if err != nil {
		slog.Error("stats", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"files":         files,
		"folders":       folders,
		"embedded":      embedded,
		"pendingThumbs": pendingThumbs,
		"pendingEmbeds": pendingEmbeds,
		"scanning":      s.Indexer.Scanning(),
		"mlAvailable":   s.ML.Available(r.Context()),
	})
}

func (s *Server) rescan(w http.ResponseWriter, r *http.Request) {
	if s.Indexer.Scanning() {
		writeError(w, http.StatusConflict, indexer.ErrScanRunning.Error())
		return
	}
	go func() {
		if err := s.Indexer.Scan(context.WithoutCancel(r.Context())); err != nil &&
			!errors.Is(err, indexer.ErrScanRunning) {
			slog.Error("rescan", "err", err)
		}
	}()
	w.WriteHeader(http.StatusAccepted)
}
