// Package web embeds the built SvelteKit app into the server binary.
//
// The Docker build copies web/build into dist/ before compiling. Without
// that, dist/ holds only a placeholder and FS returns nil.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS returns the built web UI, or nil if it wasn't built in.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}
