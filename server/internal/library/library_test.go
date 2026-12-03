package library

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestClean(t *testing.T) {
	cases := map[string]string{
		"":                "",
		"/":               "",
		".":               "",
		"photos":          "photos",
		"/photos/2024/":   "photos/2024",
		"photos//a/./b":   "photos/a/b",
		"../../etc/passw": "etc/passw",
		"a/../../b":       "b",
		`photos\2024`:     "photos/2024",
	}
	for in, want := range cases {
		got, err := Clean(in)
		if err != nil {
			t.Errorf("Clean(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
	if _, err := Clean("a\x00b"); !errors.Is(err, ErrInvalidPath) {
		t.Errorf("Clean with NUL: got %v, want ErrInvalidPath", err)
	}
}

func TestParentAndJoin(t *testing.T) {
	if got := Parent("a/b/c.jpg"); got != "a/b" {
		t.Errorf("Parent = %q", got)
	}
	if got := Parent("c.jpg"); got != "" {
		t.Errorf("Parent of top-level = %q", got)
	}
	if got := Join("", "x"); got != "x" {
		t.Errorf("Join root = %q", got)
	}
	if got := Join("a", "x"); got != "a/x" {
		t.Errorf("Join = %q", got)
	}
}

func TestEscapeLike(t *testing.T) {
	if got := EscapeLike(`50%_off\`); got != `50\%\_off\\` {
		t.Errorf("EscapeLike = %q", got)
	}
}

func TestKindOf(t *testing.T) {
	for name, want := range map[string]string{
		"IMG_0001.JPG": KindImage,
		"clip.MOV":     KindVideo,
		"notes.pdf":    KindDocument,
		"backup.tar":   KindArchive,
		"Makefile":     KindOther,
	} {
		if got, _ := KindOf(name); got != want {
			t.Errorf("KindOf(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestListStaysInsideRoot(t *testing.T) {
	base := t.TempDir()
	lib := filepath.Join(base, "library")
	outside := filepath.Join(base, "outside")
	for _, d := range []string{filepath.Join(lib, "photos"), outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(lib, "photos", "a.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A symlink that escapes the library must not be listed or followed.
	_ = os.Symlink(outside, filepath.Join(lib, "escape"))

	l, err := Open(lib)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	entries, err := l.List("")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name == "escape" {
			t.Errorf("escaping symlink was listed")
		}
	}
	if _, err := l.List("escape"); err == nil {
		t.Errorf("listing through an escaping symlink succeeded")
	}
	photos, err := l.List("photos")
	if err != nil {
		t.Fatal(err)
	}
	if len(photos) != 1 || photos[0].Path != "photos/a.jpg" || photos[0].Kind != KindImage {
		t.Errorf("unexpected listing: %+v", photos)
	}
	if _, err := l.List("photos/a.jpg"); !errors.Is(err, ErrNotDir) {
		t.Errorf("listing a file: got %v, want ErrNotDir", err)
	}
}

func TestThumbSource(t *testing.T) {
	cases := map[string]string{
		"a.JPG":      ThumbImage,
		"clip.mov":   ThumbVideo,
		"Lease.PDF":  ThumbPDF,
		"deck.pptx":  ThumbPackage,
		"budget.ods": ThumbPackage,
		"notes.txt":  ThumbNone,
		"old.doc":    ThumbNone,
		"folder":     ThumbNone,
	}
	for name, want := range cases {
		if got := ThumbSource(name); got != want {
			t.Errorf("ThumbSource(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestListHidesJunkAndInvalidNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.txt", ".dotfile", ".DS_Store", ".x" + UploadTempSuffix} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "@eaDir"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Not every filesystem can store a name that isn't UTF-8.
	_ = os.WriteFile(filepath.Join(dir, "bad\xff.txt"), []byte("x"), 0o644)

	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	entries, err := l.List("")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name)
	}
	slices.Sort(got)
	if want := []string{".dotfile", "a.txt"}; !slices.Equal(got, want) {
		t.Errorf("listed %q, want %q", got, want)
	}
}

func TestNewEntryClampsModTime(t *testing.T) {
	for _, mt := range []time.Time{time.Unix(1<<40, 0), time.Unix(-1<<40, 0)} {
		e := NewEntry("a.txt", false, 1, mt)
		if _, err := json.Marshal(e); err != nil {
			t.Errorf("entry with mtime in year %d can't be sent as JSON: %v", mt.Year(), err)
		}
	}
}
