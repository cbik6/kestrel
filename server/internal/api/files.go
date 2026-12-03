package api

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/cbik6/kestrel/server/internal/library"
	"github.com/cbik6/kestrel/server/internal/thumbs"
)

func (s *Server) listFiles(w http.ResponseWriter, r *http.Request) {
	rel, err := queryPath(r, "path")
	if err != nil {
		writeFSError(w, err)
		return
	}
	entries, err := s.Library.List(rel)
	if err != nil {
		writeFSError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": rel, "entries": entries})
}

// rawFile streams a file, with Range support for video seeking.
func (s *Server) rawFile(w http.ResponseWriter, r *http.Request) {
	rel, err := queryPath(r, "path")
	if err != nil {
		writeFSError(w, err)
		return
	}
	f, err := s.Library.Root().Open(library.OSName(rel))
	if err != nil {
		writeFSError(w, err)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeFSError(w, err)
		return
	}
	if info.IsDir() {
		writeError(w, http.StatusBadRequest, "that is a folder")
		return
	}

	h := w.Header()
	if r.URL.Query().Get("download") == "1" {
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": info.Name()}))
	}
	h.Set("X-Content-Type-Options", "nosniff")
	// Files in the library are untrusted. Sandboxing stops an uploaded HTML
	// or SVG file from running scripts as the signed-in user. PDFs are
	// exempt because browsers won't show them in a sandboxed page.
	if _, mt := library.KindOf(rel); mt != "application/pdf" {
		h.Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self'; media-src 'self'; style-src 'unsafe-inline'")
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func (s *Server) thumbnail(w http.ResponseWriter, r *http.Request) {
	rel, err := queryPath(r, "path")
	if err != nil {
		writeFSError(w, err)
		return
	}
	size, ok := thumbs.ParseSize(r.URL.Query().Get("size"))
	if !ok {
		writeError(w, http.StatusBadRequest, "size must be sm or lg")
		return
	}
	info, err := s.Library.Root().Stat(library.OSName(rel))
	if err != nil {
		writeFSError(w, err)
		return
	}
	p, err := s.Thumbs.Get(r.Context(), rel, info, size)
	if errors.Is(err, thumbs.ErrUnsupported) {
		writeError(w, http.StatusNotFound, "no thumbnail for this file")
		return
	}
	if err != nil {
		if r.Context().Err() == nil {
			slog.Warn("thumbnail failed", "path", rel, "err", err)
			writeError(w, http.StatusUnprocessableEntity, "could not create a thumbnail")
		}
		return
	}
	f, err := os.Open(p)
	if err != nil {
		writeFSError(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "image/jpeg")
	// The UI adds the file's modification time to thumbnail URLs, so a
	// changed file gets a new URL and these can be cached forever.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	http.ServeContent(w, r, "", info.ModTime(), f)
}

type pathRequest struct {
	Path string `json:"path"`
}

func (s *Server) mkdir(w http.ResponseWriter, r *http.Request) {
	var req pathRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	rel, err := library.Clean(req.Path)
	if err != nil || rel == "" {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}
	if err := s.Library.Root().Mkdir(library.OSName(rel), 0o755); err != nil {
		writeFSError(w, err)
		return
	}
	s.reindex(r.Context(), rel)
	s.writeEntry(w, rel)
}

type renameRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (s *Server) rename(w http.ResponseWriter, r *http.Request) {
	var req renameRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	from, err1 := library.Clean(req.From)
	to, err2 := library.Clean(req.To)
	if err1 != nil || err2 != nil || from == "" || to == "" {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}
	if to == from || strings.HasPrefix(to, from+"/") {
		writeError(w, http.StatusBadRequest, "can't move a folder into itself")
		return
	}
	root := s.Library.Root()
	// Rename silently replaces an existing file, so check first.
	if _, err := root.Lstat(library.OSName(to)); err == nil {
		writeError(w, http.StatusConflict, "something with that name already exists")
		return
	}
	if err := root.Rename(library.OSName(from), library.OSName(to)); err != nil {
		writeFSError(w, err)
		return
	}
	s.reindex(r.Context(), from)
	s.reindex(r.Context(), to)
	s.writeEntry(w, to)
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request) {
	rel, err := queryPath(r, "path")
	if err != nil || rel == "" {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}
	root := s.Library.Root()
	if _, err := root.Lstat(library.OSName(rel)); err != nil {
		writeFSError(w, err)
		return
	}
	if err := root.RemoveAll(library.OSName(rel)); err != nil {
		writeFSError(w, err)
		return
	}
	s.reindex(r.Context(), rel)
	w.WriteHeader(http.StatusNoContent)
}

// upload streams multipart files straight to disk without buffering them in
// memory. Add ?overwrite=1 to replace existing files.
func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	dir, err := queryPath(r, "dir")
	if err != nil {
		writeFSError(w, err)
		return
	}
	overwrite := r.URL.Query().Get("overwrite") == "1"
	info, err := s.Library.Root().Stat(library.OSName(dir))
	if err != nil {
		writeFSError(w, err)
		return
	}
	if !info.IsDir() {
		writeError(w, http.StatusBadRequest, "upload target is not a folder")
		return
	}
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "expected a multipart upload")
		return
	}

	saved := []library.Entry{}
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "malformed upload")
			return
		}
		name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
		if part.FileName() == "" {
			part.Close()
			continue
		}
		if name == "." || name == ".." || name == "/" {
			part.Close()
			writeError(w, http.StatusBadRequest, "invalid file name")
			return
		}
		entry, err := s.saveUpload(library.Join(dir, name), part, overwrite)
		part.Close()
		if err != nil {
			writeFSError(w, err)
			return
		}
		saved = append(saved, entry)
	}
	for _, e := range saved {
		s.reindex(r.Context(), e.Path)
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": saved})
}

// saveUpload writes to a hidden temporary file first and renames it into
// place, so an interrupted upload never leaves a half-written file behind.
func (s *Server) saveUpload(rel string, src io.Reader, overwrite bool) (library.Entry, error) {
	root := s.Library.Root()
	name := library.OSName(rel)
	if !overwrite {
		if _, err := root.Lstat(name); err == nil {
			return library.Entry{}, fs.ErrExist
		}
	}
	tmp := library.OSName(library.Join(library.Parent(rel), "."+path.Base(rel)+".kestrel-upload"))
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return library.Entry{}, err
	}
	if _, err := io.Copy(f, src); err != nil {
		f.Close()
		_ = root.Remove(tmp)
		return library.Entry{}, err
	}
	if err := f.Close(); err != nil {
		_ = root.Remove(tmp)
		return library.Entry{}, err
	}
	if err := root.Rename(tmp, name); err != nil {
		_ = root.Remove(tmp)
		return library.Entry{}, err
	}
	info, err := root.Stat(name)
	if err != nil {
		return library.Entry{}, err
	}
	return library.EntryFromInfo(rel, info), nil
}

// reindex updates the index after a change. Failures are only logged: the
// change itself succeeded and the next scan will catch up.
func (s *Server) reindex(ctx context.Context, rel string) {
	if err := s.Indexer.IndexPath(context.WithoutCancel(ctx), rel); err != nil {
		slog.Warn("reindex failed", "path", rel, "err", err)
	}
}

func (s *Server) writeEntry(w http.ResponseWriter, rel string) {
	info, err := s.Library.Root().Stat(library.OSName(rel))
	if err != nil {
		writeFSError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, library.EntryFromInfo(rel, info))
}
