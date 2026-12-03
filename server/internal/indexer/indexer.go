// Package indexer walks the library and keeps the files table in sync with
// what is on disk.
package indexer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cbik6/kestrel/server/internal/jobs"
	"github.com/cbik6/kestrel/server/internal/library"
)

// ErrScanRunning is returned when a full scan is requested during another.
var ErrScanRunning = errors.New("a scan is already running")

const batchSize = 1000

// uploadTempMaxAge is how old an upload's temporary file must be before a
// scan removes it as left over from an interrupted upload.
const uploadTempMaxAge = 24 * time.Hour

// Indexer scans the library into Postgres.
type Indexer struct {
	pool     *pgxpool.Pool
	lib      *library.Library
	queue    *jobs.Queue
	scanning atomic.Bool
}

// New creates an Indexer.
func New(pool *pgxpool.Pool, lib *library.Library, queue *jobs.Queue) *Indexer {
	return &Indexer{pool: pool, lib: lib, queue: queue}
}

// Scanning reports whether a full scan is in progress.
func (ix *Indexer) Scanning() bool { return ix.scanning.Load() }

// Run scans at startup and then every interval until ctx is cancelled.
// An interval of 0 scans only once.
func (ix *Indexer) Run(ctx context.Context, interval time.Duration) {
	for {
		if err := ix.Scan(ctx); err != nil && !errors.Is(err, ErrScanRunning) && ctx.Err() == nil {
			slog.Error("scan failed", "err", err)
		}
		if interval <= 0 {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

// Scan walks the whole library, records every file and folder, removes rows
// for anything that is gone, and queues thumbnail and ML work.
func (ix *Indexer) Scan(ctx context.Context) error {
	if !ix.scanning.CompareAndSwap(false, true) {
		return ErrScanRunning
	}
	defer ix.scanning.Store(false)

	start := time.Now()
	gen := start.UnixNano()
	slog.Info("scan started")
	count, err := ix.walk(ctx, "", gen)
	if err != nil {
		return err
	}

	// An empty library usually means the volume isn't mounted (a NAS that
	// is offline, a typo in docker-compose). Don't wipe the index and every
	// embedding because of that.
	if count == 0 {
		var indexed bool
		if err := ix.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM files)").Scan(&indexed); err != nil {
			return err
		}
		if indexed {
			slog.Warn("library folder is empty; keeping the existing index. Is the volume mounted?")
			return nil
		}
	}

	tag, err := ix.pool.Exec(ctx, "DELETE FROM files WHERE scan_gen < $1", gen)
	if err != nil {
		return err
	}
	slog.Info("scan finished",
		"entries", count,
		"removed", tag.RowsAffected(),
		"took", time.Since(start).Round(time.Millisecond))
	return ix.queue.EnqueuePending(ctx)
}

// IndexPath updates the index for one file or folder tree after a change
// made through the API (upload, rename, delete, new folder).
func (ix *Indexer) IndexPath(ctx context.Context, rel string) error {
	if rel == "" {
		return ix.Scan(ctx)
	}
	gen := time.Now().UnixNano()
	info, err := ix.lib.Root().Lstat(library.OSName(rel))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// Removed: drop it and everything below it.
		_, err = ix.pool.Exec(ctx,
			"DELETE FROM files WHERE path = $1 OR path LIKE $2",
			rel, library.EscapeLike(rel)+"/%")
		return err
	case err != nil:
		return err
	}

	if info.IsDir() {
		if _, err := ix.walk(ctx, rel, gen); err != nil {
			return err
		}
	} else {
		b := &batch{}
		b.add(rel, info)
		if err := ix.flush(ctx, b, gen); err != nil {
			return err
		}
	}
	if _, err := ix.pool.Exec(ctx,
		"DELETE FROM files WHERE scan_gen < $1 AND (path = $2 OR path LIKE $3)",
		gen, rel, library.EscapeLike(rel)+"/%"); err != nil {
		return err
	}
	return ix.queue.EnqueuePending(ctx)
}

// renameSQL moves the row for $1, and every row below it, to $2. Keeping the
// rows keeps their embeddings and their thumb_done and ml_done flags.
const renameSQL = `
UPDATE files SET
    path   = $2::text || substr(path, char_length($1::text) + 1),
    parent = CASE WHEN path = $1 THEN $3::text
                  ELSE $2::text || substr(parent, char_length($1::text) + 1) END,
    name   = CASE WHEN path = $1 THEN $4::text ELSE name END
WHERE path = $1 OR path LIKE $5`

// renameArgs returns the arguments of renameSQL.
func renameArgs(from, to string) []any {
	return []any{from, to, library.Parent(to), path.Base(to), library.EscapeLike(from) + "/%"}
}

// Rename updates the index after from was renamed or moved to to on disk.
func (ix *Indexer) Rename(ctx context.Context, from, to string) error {
	info, err := ix.lib.Root().Lstat(library.OSName(to))
	// A file's kind follows its extension, and so does the work it needs.
	// If that changed, index it again from scratch.
	keep := err == nil && (info.IsDir() || strings.EqualFold(path.Ext(from), path.Ext(to)))
	if keep {
		err = pgx.BeginFunc(ctx, ix.pool, func(tx pgx.Tx) error {
			// Rows for something that used to be at the new path are stale.
			if _, err := tx.Exec(ctx,
				"DELETE FROM files WHERE path = $1 OR path LIKE $2",
				to, library.EscapeLike(to)+"/%"); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, renameSQL, renameArgs(from, to)...)
			return err
		})
		if err != nil {
			slog.Warn("rename in index failed; indexing again", "from", from, "to", to, "err", err)
		}
	}
	if err := ix.IndexPath(ctx, from); err != nil {
		return err
	}
	return ix.IndexPath(ctx, to)
}

// walk records rel and everything below it, stamped with gen.
func (ix *Indexer) walk(ctx context.Context, rel string, gen int64) (int, error) {
	b := &batch{}
	count := 0
	err := walkTree(ctx, ix.lib, rel, func(p string, info fs.FileInfo) error {
		b.add(p, info)
		count++
		if b.len() >= batchSize {
			return ix.flush(ctx, b, gen)
		}
		return nil
	})
	if err != nil {
		return count, err
	}
	return count, ix.flush(ctx, b, gen)
}

// walkTree calls visit for rel and everything below it that belongs in the
// index.
func walkTree(ctx context.Context, lib *library.Library, rel string, visit func(p string, info fs.FileInfo) error) error {
	start := library.FSName(rel)
	return fs.WalkDir(lib.FS(), start, func(p string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if p == start {
				return err
			}
			slog.Warn("scan: skipping unreadable path", "path", p, "err", err)
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if p == "." {
			return nil
		}
		if library.Skip(d.Name()) {
			if d.IsDir() {
				return fs.SkipDir
			}
			sweepUploadTemp(lib, p, d)
			return nil
		}
		// Postgres only stores valid UTF-8, and the API couldn't name the
		// file in JSON either.
		if !utf8.ValidString(d.Name()) {
			slog.Warn("scan: skipping a name that is not valid UTF-8", "path", strings.ToValidUTF8(p, "\uFFFD"))
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil // links are shown when browsing but not indexed, to avoid loops
		}
		info, err := d.Info()
		if err != nil {
			return nil // removed while we were walking
		}
		return visit(p, info)
	})
}

// sweepUploadTemp removes the temporary file of an upload that was
// interrupted long ago (by a restart, for example).
func sweepUploadTemp(lib *library.Library, p string, d fs.DirEntry) {
	if d.IsDir() || !strings.HasSuffix(d.Name(), library.UploadTempSuffix) {
		return
	}
	info, err := d.Info()
	if err != nil || time.Since(info.ModTime()) < uploadTempMaxAge {
		return
	}
	if err := lib.Root().Remove(library.OSName(p)); err != nil {
		slog.Warn("scan: remove leftover upload", "path", p, "err", err)
	}
}

// batch collects rows column by column so a whole batch is written with a
// single INSERT ... SELECT FROM unnest(...).
type batch struct {
	paths, parents, names, kinds, mimes []string
	isDirs                              []bool
	sizes                               []int64
	mtimes                              []time.Time
}

func (b *batch) len() int { return len(b.paths) }

func (b *batch) add(p string, info fs.FileInfo) {
	e := library.EntryFromInfo(p, info)
	b.paths = append(b.paths, p)
	b.parents = append(b.parents, library.Parent(p))
	b.names = append(b.names, path.Base(p))
	b.isDirs = append(b.isDirs, e.IsDir)
	b.sizes = append(b.sizes, e.Size)
	b.mtimes = append(b.mtimes, e.ModTime)
	b.kinds = append(b.kinds, e.Kind)
	b.mimes = append(b.mimes, e.Mime)
}

func (b *batch) reset() {
	b.paths, b.parents, b.names = b.paths[:0], b.parents[:0], b.names[:0]
	b.kinds, b.mimes = b.kinds[:0], b.mimes[:0]
	b.isDirs, b.sizes, b.mtimes = b.isDirs[:0], b.sizes[:0], b.mtimes[:0]
}

// A changed size or modification time clears thumb_done and ml_done, which
// makes EnqueuePending redo that work.
const upsertSQL = `
INSERT INTO files (path, parent, name, is_dir, size, mtime, kind, mime, scan_gen)
SELECT u.path, u.parent, u.name, u.is_dir, u.size, u.mtime, u.kind, u.mime, $9::bigint
FROM unnest($1::text[], $2::text[], $3::text[], $4::bool[], $5::bigint[],
            $6::timestamptz[], $7::text[], $8::text[])
     AS u(path, parent, name, is_dir, size, mtime, kind, mime)
ON CONFLICT (path) DO UPDATE SET
    parent     = EXCLUDED.parent,
    name       = EXCLUDED.name,
    is_dir     = EXCLUDED.is_dir,
    size       = EXCLUDED.size,
    mtime      = EXCLUDED.mtime,
    kind       = EXCLUDED.kind,
    mime       = EXCLUDED.mime,
    scan_gen   = EXCLUDED.scan_gen,
    thumb_done = files.thumb_done AND files.size = EXCLUDED.size AND files.mtime = EXCLUDED.mtime,
    ml_done    = files.ml_done    AND files.size = EXCLUDED.size AND files.mtime = EXCLUDED.mtime`

func (ix *Indexer) flush(ctx context.Context, b *batch, gen int64) error {
	if b.len() == 0 {
		return nil
	}
	defer b.reset()
	_, err := ix.pool.Exec(ctx, upsertSQL,
		b.paths, b.parents, b.names, b.isDirs, b.sizes, b.mtimes, b.kinds, b.mimes, gen)
	// 22xxx is a data exception: a value the database won't take, such as
	// a timestamp out of range. One such row must not lose the whole batch,
	// or the scan, so save the rows one at a time and leave the bad ones out.
	var pgErr *pgconn.PgError
	if err == nil || !errors.As(err, &pgErr) || !strings.HasPrefix(pgErr.Code, "22") {
		return wrapFlush(err)
	}
	for i := range b.len() {
		if _, err := ix.pool.Exec(ctx, upsertSQL,
			b.paths[i:i+1], b.parents[i:i+1], b.names[i:i+1], b.isDirs[i:i+1], b.sizes[i:i+1],
			b.mtimes[i:i+1], b.kinds[i:i+1], b.mimes[i:i+1], gen); err != nil {
			if !errors.As(err, &pgErr) || !strings.HasPrefix(pgErr.Code, "22") {
				return wrapFlush(err)
			}
			slog.Warn("scan: skipping a file the database rejected", "path", b.paths[i], "err", err)
		}
	}
	return nil
}

func wrapFlush(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("save scan batch: %w", err)
}
