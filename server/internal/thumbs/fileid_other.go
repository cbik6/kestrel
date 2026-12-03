//go:build !unix

package thumbs

import "io/fs"

// fileID identifies a file by its path where inodes aren't available, so a
// renamed file gets a new thumbnail.
func fileID(rel string, info fs.FileInfo) string { return rel }
