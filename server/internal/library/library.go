// Package library gives safe access to the folder Kestrel browses.
//
// Every filesystem operation goes through an os.Root, so a request can never
// reach outside the library folder, not even through a symlink.
package library

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrInvalidPath = errors.New("invalid path")
	ErrNotDir      = errors.New("not a directory")
)

// Library is the root folder that Kestrel serves.
type Library struct {
	dir  string
	root *os.Root
}

// Open opens dir as the library root.
func Open(dir string) (*Library, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	return &Library{dir: abs, root: root}, nil
}

// Close releases the root handle.
func (l *Library) Close() error { return l.root.Close() }

// Root returns the os.Root for direct operations. Pass names through OSName.
func (l *Library) Root() *os.Root { return l.root }

// FS returns the library as an fs.FS. Pass names through FSName.
func (l *Library) FS() fs.FS { return l.root.FS() }

// Abs returns the absolute OS path of rel. Only use it for external tools
// such as ffmpeg, after checking rel through Root.
func (l *Library) Abs(rel string) string {
	return filepath.Join(l.dir, filepath.FromSlash(rel))
}

// Entry describes a file or folder for the API.
type Entry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	Kind    string    `json:"kind"`
	Mime    string    `json:"mime,omitempty"`
	// Thumb is true when Kestrel may be able to make a thumbnail. Office
	// files only have one if the app that saved them stored a preview.
	Thumb bool `json:"thumb,omitempty"`
}

// NewEntry builds an Entry for the slash-separated relative path p.
func NewEntry(p string, isDir bool, size int64, modTime time.Time) Entry {
	e := Entry{Name: path.Base(p), Path: p, IsDir: isDir, ModTime: modTime.UTC()}
	if p == "" {
		e.Name = ""
	}
	if isDir {
		e.Kind = KindFolder
	} else {
		e.Size = size
		e.Kind, e.Mime = KindOf(p)
		e.Thumb = ThumbSource(p) != ThumbNone
	}
	return e
}

// EntryFromInfo builds an Entry from file info.
func EntryFromInfo(p string, info fs.FileInfo) Entry {
	return NewEntry(p, info.IsDir(), info.Size(), info.ModTime())
}

// List returns the entries of the directory rel, read straight from disk.
func (l *Library) List(rel string) ([]Entry, error) {
	info, err := l.root.Stat(OSName(rel))
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, ErrNotDir
	}
	des, err := fs.ReadDir(l.root.FS(), FSName(rel))
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(des))
	for _, de := range des {
		p := Join(rel, de.Name())
		info, err := de.Info()
		if err != nil {
			continue
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			// os.Root only follows links that stay inside the library;
			// links that point outside are left out.
			target, err := l.root.Stat(OSName(p))
			if err != nil {
				continue
			}
			info = target
		}
		out = append(out, EntryFromInfo(p, info))
	}
	return out, nil
}

// Clean turns a client-supplied path into a slash-separated path relative to
// the library root. The root itself is "". ".." segments can't climb above
// the root.
func Clean(p string) (string, error) {
	if strings.ContainsRune(p, 0) {
		return "", ErrInvalidPath
	}
	p = strings.ReplaceAll(p, "\\", "/")
	return strings.TrimPrefix(path.Clean("/"+p), "/"), nil
}

// OSName converts a relative path for use with os.Root.
func OSName(rel string) string {
	if rel == "" {
		return "."
	}
	return filepath.FromSlash(rel)
}

// FSName converts a relative path for use with fs.FS.
func FSName(rel string) string {
	if rel == "" {
		return "."
	}
	return rel
}

// Join joins a directory and a name into a relative path.
func Join(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

// Parent returns the parent directory of rel ("" for top-level entries).
func Parent(rel string) string {
	if i := strings.LastIndexByte(rel, '/'); i >= 0 {
		return rel[:i]
	}
	return ""
}

// EscapeLike escapes s for use inside a SQL LIKE pattern.
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Skip reports whether the scanner should ignore a file or folder name:
// hidden files and the system folders NAS boxes and OSes leave behind.
func Skip(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "@eaDir", "#recycle", "#snapshot", "$RECYCLE.BIN", "System Volume Information", "lost+found":
		return true
	}
	return false
}
