// Command kestrel runs the Kestrel server: the API, the web UI, the library
// scanner and the background job workers, in one process.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/cbik6/kestrel/server/internal/api"
	"github.com/cbik6/kestrel/server/internal/config"
	"github.com/cbik6/kestrel/server/internal/db"
	"github.com/cbik6/kestrel/server/internal/indexer"
	"github.com/cbik6/kestrel/server/internal/jobs"
	"github.com/cbik6/kestrel/server/internal/library"
	"github.com/cbik6/kestrel/server/internal/ml"
	"github.com/cbik6/kestrel/server/internal/thumbs"
	"github.com/cbik6/kestrel/server/internal/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("kestrel stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	lib, err := library.Open(cfg.LibraryDir)
	if err != nil {
		return fmt.Errorf("open library %s: %w", cfg.LibraryDir, err)
	}
	defer lib.Close()

	thumbSvc, err := thumbs.New(lib, filepath.Join(cfg.CacheDir, "thumbs"), cfg.Workers)
	if err != nil {
		return fmt.Errorf("thumbnail cache: %w", err)
	}
	mlClient := ml.New(cfg.MLURL)
	queue := jobs.New(pool, lib, thumbSvc, mlClient)
	idx := indexer.New(pool, lib, queue)

	go queue.Run(ctx, cfg.Workers)
	go idx.Run(ctx, cfg.ScanInterval)

	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: api.New(api.Deps{
			Config:  cfg,
			Pool:    pool,
			Library: lib,
			Thumbs:  thumbSvc,
			ML:      mlClient,
			Indexer: idx,
			Queue:   queue,
			Web:     web.FS(),
		}).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// No read or write timeouts: uploads and video streams can be long.
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("kestrel listening",
			"addr", cfg.Addr,
			"library", cfg.LibraryDir,
			"ml", cfg.MLURL != "",
			"read_only", cfg.ReadOnly)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
