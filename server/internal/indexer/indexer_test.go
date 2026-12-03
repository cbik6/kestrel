package indexer

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/cbik6/kestrel/server/internal/library"
)

func walked(t *testing.T, dir string) []string {
	t.Helper()
	lib, err := library.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	var got []string
	err = walkTree(context.Background(), lib, "", func(p string, info fs.FileInfo) error {
		got = append(got, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

func TestWalkSkipsInvalidUTF8Names(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"docs/good.txt", "docs/bad\xff.txt"} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte("x"), 0o644); err != nil {
			t.Skipf("this filesystem can't store a name that is not UTF-8: %v", err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "bad\xfe dir"), 0o755); err != nil {
		t.Skipf("this filesystem can't store a name that is not UTF-8: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad\xfe dir", "inside.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	// The bad names are left out and the walk carries on past them.
	want := []string{"docs", "docs/good.txt"}
	if got := walked(t, dir); !slices.Equal(got, want) {
		t.Errorf("walked %q, want %q", got, want)
	}
}

func TestWalkSweepsOldUploadTemps(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, ".stale"+library.UploadTempSuffix)
	fresh := filepath.Join(dir, ".fresh"+library.UploadTempSuffix)
	for _, p := range []string{stale, fresh, filepath.Join(dir, "kept.txt")} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * uploadTempMaxAge)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}

	if got := walked(t, dir); !slices.Equal(got, []string{"kept.txt"}) {
		t.Errorf("walked %q, want only kept.txt", got)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Errorf("an old leftover upload was not removed")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("an upload that may still be running was removed")
	}
}

func TestRenameArgs(t *testing.T) {
	tests := []struct {
		from, to string
		want     []any
	}{
		{"a.jpg", "b.jpg", []any{"a.jpg", "b.jpg", "", "b.jpg", "a.jpg/%"}},
		{"photos/2024", "archive/old/2024", []any{"photos/2024", "archive/old/2024", "archive/old", "2024", "photos/2024/%"}},
		// LIKE wildcards in the old name must only match themselves.
		{"100%_done", "done", []any{"100%_done", "done", "", "done", `100\%\_done/%`}},
	}
	for _, tt := range tests {
		if got := renameArgs(tt.from, tt.to); !slices.Equal(got, tt.want) {
			t.Errorf("renameArgs(%q, %q) = %q, want %q", tt.from, tt.to, got, tt.want)
		}
	}
}
