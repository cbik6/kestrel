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
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cbik6/kestrel/server/internal/jobs"
	"github.com/cbik6/kestrel/server/internal/library"
)

// ErrScanRunning is returned when a full scan is requested during another.
var ErrScanRunning = errors.New("a scan is already running")

const batchSize = 1000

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

// walk records rel and everything below it, stamped with gen.
func (ix *Indexer) walk(ctx context.Context, rel string, gen int64) (int, error) {
	start := library.FSName(rel)
	b := &batch{}
	count := 0
	err := fs.WalkDir(ix.lib.FS(), start, func(p string, d fs.DirEntry, err error) error {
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
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil // links are shown when browsing but not indexed, to avoid loops
		}
		info, err := d.Info()
		if err != nil {
			return nil // removed while we were walking
		}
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
	_, err := ix.pool.Exec(ctx, upsertSQL,
		b.paths, b.parents, b.names, b.isDirs, b.sizes, b.mtimes, b.kinds, b.mimes, gen)
	if err != nil {
		return fmt.Errorf("save scan batch: %w", err)
	}
	b.reset()
	return nil
}
