package api

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"strings"
	"unicode/utf8"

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
	// Always send the name, so a file opened in the browser and then saved
	// from there keeps it.
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	h.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": info.Name()}))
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
	if to == from {
		s.writeEntry(w, to) // nothing to do
		return
	}
	if strings.HasPrefix(to, from+"/") {
		writeError(w, http.StatusBadRequest, "can't move a folder into itself")
		return
	}
	root := s.Library.Root()
	// Rename silently replaces an existing file, so check first. On a
	// case-insensitive disk, "Photo.JPG" -> "photo.jpg" finds the file itself:
	// that is a rename of the same file, not a clash.
	if toInfo, err := root.Lstat(library.OSName(to)); err == nil {
		fromInfo, ferr := root.Lstat(library.OSName(from))
		if ferr != nil || !strings.EqualFold(from, to) || !os.SameFile(fromInfo, toInfo) {
			writeError(w, http.StatusConflict, "something with that name already exists")
			return
		}
	}
	if err := root.Rename(library.OSName(from), library.OSName(to)); err != nil {
		writeFSError(w, err)
		return
	}
	if err := s.Indexer.Rename(context.WithoutCancel(r.Context()), from, to); err != nil {
		slog.Warn("reindex failed", "from", from, "to", to, "err", err)
	}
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
	err = root.RemoveAll(library.OSName(rel))
	// Reindex even after an error: part of a folder may be gone.
	s.reindex(r.Context(), rel)
	if err != nil {
		writeFSError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var (
	errMalformedUpload = errors.New("malformed upload")
	errInvalidName     = errors.New("invalid file name")
)

// fileError is an error about one file of an upload.
type fileError struct {
	name string
	err  error
}

func (e *fileError) Error() string { return e.name + ": " + e.err.Error() }
func (e *fileError) Unwrap() error { return e.err }

// upload streams multipart files straight to disk without buffering them in
// memory. A file whose name is taken is skipped and reported in "conflicts";
// add ?overwrite=1 to replace existing files instead.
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
	// The body as sent, kept so an error can drain it: once the limit reader
	// has failed it returns nothing more.
	body := r.Body
	if s.Config.MaxUpload > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, s.Config.MaxUpload)
	}
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "expected a multipart upload")
		return
	}

	saved, conflicts, err := s.saveUploads(mr, dir, overwrite)
	// Files saved before an error are kept, so they are indexed either way.
	for _, e := range saved {
		s.reindex(r.Context(), e.Path)
	}
	if err != nil {
		// A browser doesn't read the response until it has sent the whole
		// upload, and reports a network error if the connection closes
		// first. Read the rest so that the message arrives.
		// Bounded, so a huge upload can't keep the handler reading forever.
		_, _ = io.Copy(io.Discard, io.LimitReader(body, maxUploadDrain))
		status, msg := http.StatusBadRequest, err.Error()
		var fe *fileError
		named := errors.As(err, &fe)
		if !errors.Is(err, errMalformedUpload) && !errors.Is(err, errInvalidName) {
			status, msg = fsError(err)
			if named {
				msg = fe.name + ": " + msg
			}
		}
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": saved, "conflicts": conflicts})
}

// maxUploadDrain is how much of a failed upload is read and thrown away so
// the browser gets the error response; past it the connection is closed.
const maxUploadDrain = 1 << 30

// saveUploads saves every file in the upload to dir. It returns the files
// it saved and the names it skipped because they were taken, also when it
// stops early with an error.
func (s *Server) saveUploads(mr *multipart.Reader, dir string, overwrite bool) (saved []library.Entry, conflicts []string, err error) {
	saved, conflicts = []library.Entry{}, []string{}
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			return saved, conflicts, nil
		}
		if err != nil {
			var tooLarge *http.MaxBytesError
			if !errors.As(err, &tooLarge) {
				err = errMalformedUpload
			}
			return saved, conflicts, err
		}
		if part.FileName() == "" {
			part.Close()
			continue
		}
		name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
		if name == "." || name == ".." || name == "/" || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
			part.Close()
			return saved, conflicts, &fileError{strings.ToValidUTF8(part.FileName(), "\uFFFD"), errInvalidName}
		}
		entry, err := s.saveUpload(library.Join(dir, name), part, overwrite)
		if errors.Is(err, fs.ErrExist) {
			// Skip this file's data and carry on with the rest.
			_, err = io.Copy(io.Discard, part)
			conflicts = append(conflicts, name)
		} else if err == nil {
			saved = append(saved, entry)
		}
		part.Close()
		if err != nil {
			var tooLarge *http.MaxBytesError
			if !errors.As(err, &tooLarge) && errors.Is(err, io.ErrUnexpectedEOF) {
				return saved, conflicts, errMalformedUpload
			}
			return saved, conflicts, &fileError{name, err}
		}
	}
}

// saveUpload writes to a hidden temporary file first and renames it into
// place, so an interrupted upload never leaves a half-written file behind.
// The temporary name is random: two uploads of the same name don't share
// it, and it is short however long the real name is.
func (s *Server) saveUpload(rel string, src io.Reader, overwrite bool) (library.Entry, error) {
	root := s.Library.Root()
	name := library.OSName(rel)
	if info, err := root.Lstat(name); err == nil && (!overwrite || info.IsDir()) {
		return library.Entry{}, fs.ErrExist
	}
	tmp := library.OSName(library.Join(library.Parent(rel), "."+rand.Text()+library.UploadTempSuffix))
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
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
