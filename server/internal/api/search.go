package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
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
	// minSmartScore is the cosine similarity below which a smart-search
	// result is noise: CLIP scores every image against every query.
	minSmartScore = 0.2

	recentDefault = 50
	recentMax     = 200
)

// search finds files by name (mode=name, the default) or by what's in them
// (mode=smart, using CLIP embeddings from the ML service). "truncated" is
// true when there were more results than the limit.
func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []library.Entry{}, "truncated": false})
		return
	}
	ctx := r.Context()

	// Both queries ask for one row more than the limit, to tell whether
	// there were more.
	var rows pgx.Rows
	var err error
	limit, smart := nameSearchLimit, false
	switch r.URL.Query().Get("mode") {
	case "", "name":
		rows, err = s.Pool.Query(ctx, `
			SELECT path, is_dir, size, mtime, 0::float8 FROM files
			WHERE name ILIKE $1
			ORDER BY is_dir DESC, name
			LIMIT $2`, "%"+library.EscapeLike(q)+"%", limit+1)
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
		limit, smart = smartSearchLimit, true
		rows, err = s.Pool.Query(ctx, `
			SELECT f.path, f.is_dir, f.size, f.mtime, 1 - (e.embedding <=> $1::text::vector)
			FROM file_embeddings e JOIN files f ON f.id = e.file_id
			ORDER BY e.embedding <=> $1::text::vector
			LIMIT $2`, ml.VectorLiteral(emb.Vector), limit+1)
	default:
		writeError(w, http.StatusBadRequest, "mode must be name or smart")
		return
	}
	if err != nil {
		slog.Error("search", "err", err)
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	entries, scores, err := readEntries(rows)
	if err != nil {
		slog.Error("search", "err", err)
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	if smart {
		// Rows come best first, so everything after the first weak one
		// is weak too.
		for i := range entries {
			if scores[i] < minSmartScore {
				entries = entries[:i]
				break
			}
			score := min(scores[i], 1)
			entries[i].Score = &score
		}
	}
	truncated := len(entries) > limit
	if truncated {
		entries = entries[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "truncated": truncated})
}

// recent lists the files that changed last, newest first, from the index.
func (s *Server) recent(w http.ResponseWriter, r *http.Request) {
	limit := recentDefault
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "limit must be a positive number")
			return
		}
		limit = min(n, recentMax)
	}
	rows, err := s.Pool.Query(r.Context(), `
		SELECT path, is_dir, size, mtime, 0::float8 FROM files
		WHERE NOT is_dir
		ORDER BY mtime DESC, id DESC
		LIMIT $1`, limit)
	if err == nil {
		var entries []library.Entry
		if entries, _, err = readEntries(rows); err == nil {
			writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
			return
		}
	}
	slog.Error("recent", "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

// readEntries reads rows of (path, is_dir, size, mtime, score) and closes
// them.
func readEntries(rows pgx.Rows) ([]library.Entry, []float64, error) {
	defer rows.Close()
	entries, scores := []library.Entry{}, []float64{}
	for rows.Next() {
		var (
			p     string
			isDir bool
			size  int64
			mtime time.Time
			score float64
		)
		if err := rows.Scan(&p, &isDir, &size, &mtime, &score); err != nil {
			return nil, nil, err
		}
		entries = append(entries, library.NewEntry(p, isDir, size, mtime))
		scores = append(scores, score)
	}
	return entries, scores, rows.Err()
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	var files, folders, bytes, embedded, pendingThumbs, pendingEmbeds int64
	err := s.Pool.QueryRow(r.Context(), `
		SELECT
			(SELECT count(*) FROM files WHERE NOT is_dir),
			(SELECT count(*) FROM files WHERE is_dir),
			(SELECT coalesce(sum(size), 0)::bigint FROM files WHERE NOT is_dir),
			(SELECT count(*) FROM file_embeddings),
			(SELECT count(*) FROM jobs WHERE kind = 'thumb'),
			(SELECT count(*) FROM jobs WHERE kind = 'embed')`,
	).Scan(&files, &folders, &bytes, &embedded, &pendingThumbs, &pendingEmbeds)
	if err != nil {
		slog.Error("stats", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	// Embedding jobs wait while the ML service is off, down or loading its
	// models; counting them would show work in progress that isn't.
	mlState := s.ML.State(r.Context())
	if mlState != ml.StateOK {
		pendingEmbeds = 0
	}
	diskTotal, diskFree := s.Library.Disk()
	writeJSON(w, http.StatusOK, map[string]any{
		"files":         files,
		"folders":       folders,
		"bytes":         bytes,
		"diskTotal":     diskTotal,
		"diskFree":      diskFree,
		"embedded":      embedded,
		"pendingThumbs": pendingThumbs,
		"pendingEmbeds": pendingEmbeds,
		"scanning":      s.Indexer.Scanning(),
		"mlState":       mlState,
		"mlAvailable":   mlState == ml.StateOK,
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
