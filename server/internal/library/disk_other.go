//go:build !(linux || darwin || freebsd)

package library

// Disk returns the size of the filesystem that holds the library and the
// space still free for Kestrel to use, in bytes. Both are 0 if unknown.
func (l *Library) Disk() (total, free int64) { return 0, 0 }
