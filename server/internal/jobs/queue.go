// Package jobs runs background work (thumbnails, ML embeddings) from a queue
// stored in Postgres, so no separate queue service is needed.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cbik6/kestrel/server/internal/library"
	"github.com/cbik6/kestrel/server/internal/ml"
	"github.com/cbik6/kestrel/server/internal/thumbs"
)

// Job kinds.
const (
	KindThumb = "thumb"
	KindEmbed = "embed"
)

const maxAttempts = 3

// Queue hands out jobs to a pool of workers.
type Queue struct {
	pool   *pgxpool.Pool
	lib    *library.Library
	thumbs *thumbs.Service
	ml     *ml.Client
	wake   chan struct{}
}

// New creates a queue. ml may be nil.
func New(pool *pgxpool.Pool, lib *library.Library, th *thumbs.Service, mlc *ml.Client) *Queue {
	return &Queue{pool: pool, lib: lib, thumbs: th, ml: mlc, wake: make(chan struct{}, 1)}
}

// Wake nudges an idle worker to check for new jobs.
func (q *Queue) Wake() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

// EnqueuePending queues thumbnail and embedding work for every file that
// still needs it. It is cheap to call often: partial indexes cover both
// queries and existing jobs are left alone.
func (q *Queue) EnqueuePending(ctx context.Context) error {
	if _, err := q.pool.Exec(ctx, `
		INSERT INTO jobs (kind, file_id)
		SELECT 'thumb', id FROM files WHERE NOT thumb_done AND kind IN ('image', 'video', 'document')
		ON CONFLICT (kind, file_id) DO NOTHING`); err != nil {
		return fmt.Errorf("enqueue thumbnails: %w", err)
	}
	if q.ml.Enabled() {
		if _, err := q.pool.Exec(ctx, `
			INSERT INTO jobs (kind, file_id)
			SELECT 'embed', id FROM files WHERE NOT ml_done AND kind IN ('image', 'video')
			ON CONFLICT (kind, file_id) DO NOTHING`); err != nil {
			return fmt.Errorf("enqueue embeddings: %w", err)
		}
	}
	q.Wake()
	return nil
}

// Run starts `workers` workers and blocks until ctx is cancelled.
func (q *Queue) Run(ctx context.Context, workers int) {
	if err := recoverJobs(ctx, q.pool); err != nil {
		slog.Error("reset running jobs", "err", err)
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q.worker(ctx)
		}()
	}
	wg.Wait()
}

// execer is the part of the connection pool that recoverJobs needs.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// recoverJobs puts jobs left running by a crash or restart back in the
// queue. A job that was already on its last attempt is dropped instead and
// its file marked done, the same as in fail: a file that crashes the server
// every time it is processed would otherwise be retried on every start.
func recoverJobs(ctx context.Context, db execer) error {
	for _, sql := range []string{
		`UPDATE files SET thumb_done = true WHERE id IN (
			SELECT file_id FROM jobs WHERE status = 'running' AND attempts >= $1 AND kind = 'thumb')`,
		`UPDATE files SET ml_done = true WHERE id IN (
			SELECT file_id FROM jobs WHERE status = 'running' AND attempts >= $1 AND kind = 'embed')`,
		`DELETE FROM jobs WHERE status = 'running' AND attempts >= $1`,
	} {
		tag, err := db.Exec(ctx, sql, maxAttempts)
		if err != nil {
			return err
		}
		if n := tag.RowsAffected(); n > 0 && strings.HasPrefix(sql, "DELETE") {
			slog.Warn("dropped jobs that never finished", "jobs", n)
		}
	}
	_, err := db.Exec(ctx, "UPDATE jobs SET status = 'pending' WHERE status = 'running'")
	return err
}

type job struct {
	id       int64
	kind     string
	fileID   int64
	attempts int
}

func (q *Queue) worker(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		j, err := q.claim(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("claim job", "err", err)
		}
		if j != nil {
			q.Wake() // there may be more work: let another idle worker look
			q.process(ctx, j)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-q.wake:
		case <-ticker.C:
		}
	}
}

func (q *Queue) claim(ctx context.Context) (*job, error) {
	kinds := []string{KindThumb}
	// Leave embedding jobs queued while the ML service is down or still
	// loading models, instead of burning their attempts.
	if q.ml.Available(ctx) {
		kinds = append(kinds, KindEmbed)
	}
	var j job
	err := q.pool.QueryRow(ctx, `
		UPDATE jobs SET status = 'running', attempts = attempts + 1, updated_at = now()
		WHERE id = (
			SELECT id FROM jobs
			WHERE status = 'pending' AND run_after <= now() AND kind = ANY($1)
			ORDER BY id
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, kind, file_id, attempts`, kinds,
	).Scan(&j.id, &j.kind, &j.fileID, &j.attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (q *Queue) process(ctx context.Context, j *job) {
	var rel string
	err := q.pool.QueryRow(ctx, "SELECT path FROM files WHERE id = $1", j.fileID).Scan(&rel)
	if errors.Is(err, pgx.ErrNoRows) {
		return // the file was removed; its job went with it (ON DELETE CASCADE)
	}
	if err == nil {
		err = q.run(ctx, j, rel)
	}
	if ctx.Err() != nil {
		return // shutting down; Run resets the job on the next start
	}
	if err == nil {
		if _, err := q.pool.Exec(ctx, "DELETE FROM jobs WHERE id = $1", j.id); err != nil {
			slog.Error("delete finished job", "id", j.id, "err", err)
		}
		return
	}
	q.fail(ctx, j, rel, err)
}

// run does the work of one job. A panic (a decoder bug on a damaged file,
// say) fails the job instead of stopping the server.
func (q *Queue) run(ctx context.Context, j *job, rel string) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("panic: %v", v)
		}
	}()
	switch j.kind {
	case KindThumb:
		return q.makeThumb(ctx, j.fileID, rel)
	case KindEmbed:
		return q.embed(ctx, j.fileID, rel)
	}
	return fmt.Errorf("unknown job kind %q", j.kind)
}

func (q *Queue) fail(ctx context.Context, j *job, rel string, cause error) {
	// A cancelled job says nothing about the file: give the attempt back.
	if errors.Is(cause, context.Canceled) {
		if _, err := q.pool.Exec(ctx, `
			UPDATE jobs SET status = 'pending', attempts = attempts - 1,
			                run_after = now() + interval '1 minute', updated_at = now()
			WHERE id = $1`, j.id); err != nil {
			slog.Error("requeue job", "id", j.id, "err", err)
		}
		return
	}
	permanent := j.attempts >= maxAttempts ||
		errors.Is(cause, thumbs.ErrUnsupported) ||
		errors.Is(cause, fs.ErrNotExist)
	if !permanent {
		backoff := time.Duration(j.attempts*j.attempts) * time.Minute
		if _, err := q.pool.Exec(ctx, `
			UPDATE jobs SET status = 'pending', run_after = now() + make_interval(secs => $2),
			                last_error = $3, updated_at = now()
			WHERE id = $1`, j.id, backoff.Seconds(), cause.Error()); err != nil {
			slog.Error("requeue job", "id", j.id, "err", err)
		}
		return
	}

	slog.Warn("giving up on job", "kind", j.kind, "path", rel, "err", cause)
	// Mark the file done so it isn't retried until it changes on disk.
	column := "thumb_done"
	if j.kind == KindEmbed {
		column = "ml_done"
	}
	if _, err := q.pool.Exec(ctx, "UPDATE files SET "+column+" = true WHERE id = $1", j.fileID); err != nil {
		slog.Error("mark file done", "id", j.fileID, "err", err)
	}
	if _, err := q.pool.Exec(ctx, "DELETE FROM jobs WHERE id = $1", j.id); err != nil {
		slog.Error("delete failed job", "id", j.id, "err", err)
	}
}

func (q *Queue) makeThumb(ctx context.Context, fileID int64, rel string) error {
	info, err := q.lib.Root().Stat(library.OSName(rel))
	if err != nil {
		return err
	}
	if _, err := q.thumbs.GetForJob(ctx, rel, info, thumbs.Small); err != nil {
		return err
	}
	_, err = q.pool.Exec(ctx, "UPDATE files SET thumb_done = true WHERE id = $1", fileID)
	return err
}

func (q *Queue) embed(ctx context.Context, fileID int64, rel string) error {
	info, err := q.lib.Root().Stat(library.OSName(rel))
	if err != nil {
		return err
	}
	// The small thumbnail is already decoded, oriented and resized, so it's
	// much cheaper to send than the original (CLIP only needs 224 px).
	thumbPath, err := q.thumbs.GetForJob(ctx, rel, info, thumbs.Small)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(thumbPath)
	if err != nil {
		return err
	}
	emb, err := q.ml.EmbedImage(ctx, data)
	if err != nil {
		return err
	}
	if _, err := q.pool.Exec(ctx, `
		INSERT INTO file_embeddings (file_id, model, embedding)
		VALUES ($1, $2, $3::text::vector)
		ON CONFLICT (file_id) DO UPDATE
		SET model = EXCLUDED.model, embedding = EXCLUDED.embedding, created_at = now()`,
		fileID, emb.Model, ml.VectorLiteral(emb.Vector)); err != nil {
		return err
	}
	_, err = q.pool.Exec(ctx, "UPDATE files SET ml_done = true WHERE id = $1", fileID)
	return err
}
