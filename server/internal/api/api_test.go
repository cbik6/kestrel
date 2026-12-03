package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/cbik6/kestrel/server/internal/library"
)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	lib, err := library.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lib.Close() })
	return New(Deps{Library: lib}), dir
}

// uploadBody builds a multipart upload from name, content pairs.
func uploadBody(t *testing.T, files ...string) *multipart.Reader {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for i := 0; i < len(files); i += 2 {
		part, err := mw.CreateFormFile("file", files[i])
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte(files[i+1]))
	}
	mw.Close()
	return multipart.NewReader(&buf, mw.Boundary())
}

func TestUploadConflictsContinueTheBatch(t *testing.T) {
	s, dir := newTestServer(t)
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("x", 1<<20) // the clashing file's data must be skipped, not parsed

	saved, conflicts, err := s.saveUploads(uploadBody(t, "a.txt", "A", "b.txt", big, "c.txt", "C"), "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 2 || saved[0].Path != "a.txt" || saved[1].Path != "c.txt" {
		t.Errorf("saved %+v, want a.txt and c.txt", saved)
	}
	if len(conflicts) != 1 || conflicts[0] != "b.txt" {
		t.Errorf("conflicts %v, want [b.txt]", conflicts)
	}
	for name, want := range map[string]string{"a.txt": "A", "b.txt": "old", "c.txt": "C"} {
		if got, _ := os.ReadFile(filepath.Join(dir, name)); string(got) != want {
			t.Errorf("%s contains %.20q, want %q", name, got, want)
		}
	}

	saved, conflicts, err = s.saveUploads(uploadBody(t, "b.txt", "new"), "", true)
	if err != nil || len(saved) != 1 || len(conflicts) != 0 {
		t.Errorf("overwrite: saved %+v, conflicts %v, err %v", saved, conflicts, err)
	}
	if conflicts == nil {
		t.Errorf("conflicts must be an empty list, not nil, so it is [] in JSON")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "b.txt")); string(got) != "new" {
		t.Errorf("b.txt contains %q after overwrite, want %q", got, "new")
	}

	entries, err := s.Library.List("")
	if err != nil || len(entries) != 3 {
		t.Errorf("listing after uploads: %+v, %v; want three files and no temporary ones", entries, err)
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".*"+library.UploadTempSuffix))
	if len(left) != 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
}

func TestUploadErrorsNameTheFile(t *testing.T) {
	s, _ := newTestServer(t)
	saved, _, err := s.saveUploads(uploadBody(t, "ok.txt", "1", "..", "2"), "", false)
	if err == nil || !strings.Contains(err.Error(), `..`) || len(saved) != 1 {
		t.Errorf("saved %+v, err %v; want ok.txt saved and an error naming the bad file", saved, err)
	}
}

func TestErrorsAreJSON(t *testing.T) {
	s, _ := newTestServer(t)
	h := s.Handler()
	tests := []struct {
		method, path string
		header       [2]string
		want         int
	}{
		{method: "GET", path: "/api/nope", want: http.StatusNotFound},
		{method: "GET", path: "/api/files/nope", want: http.StatusNotFound},
		{method: "PUT", path: "/api/health", want: http.StatusMethodNotAllowed},
		{method: "POST", path: "/api/files/mkdir", header: [2]string{"Sec-Fetch-Site", "cross-site"}, want: http.StatusForbidden},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		if tt.header[0] != "" {
			req.Header.Set(tt.header[0], tt.header[1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		checkJSONError(t, tt.method+" "+tt.path, rec, tt.want)
	}
}

func TestPanicIsJSON(t *testing.T) {
	h := recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	checkJSONError(t, "panic", rec, http.StatusInternalServerError)
}

func checkJSONError(t *testing.T, what string, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("%s: status %d, want %d", what, rec.Code, status)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s: Content-Type %q, want application/json", what, ct)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error == "" {
		t.Errorf("%s: body %q is not {\"error\": ...}", what, rec.Body)
	}
}

func TestFSErrorStatuses(t *testing.T) {
	tests := []struct {
		err  error
		want int
	}{
		{&os.PathError{Op: "write", Path: "x", Err: syscall.ENOSPC}, http.StatusInsufficientStorage},
		{&os.PathError{Op: "open", Path: "x", Err: syscall.ENOTDIR}, http.StatusBadRequest},
		{&os.PathError{Op: "open", Path: "x", Err: syscall.ENAMETOOLONG}, http.StatusBadRequest},
		{&os.LinkError{Op: "rename", Old: "x", New: "y", Err: syscall.EXDEV}, http.StatusBadRequest},
		{&os.PathError{Op: "mkdir", Path: "x", Err: syscall.EROFS}, http.StatusForbidden},
		{fmt.Errorf("upload: %w", &http.MaxBytesError{Limit: 1 << 20}), http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		if got, msg := fsError(tt.err); got != tt.want {
			t.Errorf("fsError(%v) = %d %q, want %d", tt.err, got, msg, tt.want)
		}
	}
	if _, msg := fsError(syscall.ENOSPC); msg != "Not enough free space on the server" {
		t.Errorf("disk-full message is %q", msg)
	}
}

func TestWriteJSONReportsEncodingErrors(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, map[string]any{"bad": func() {}})
	checkJSONError(t, "unencodable value", rec, http.StatusInternalServerError)
}
