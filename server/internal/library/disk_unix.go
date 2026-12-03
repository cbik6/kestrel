//go:build linux || darwin || freebsd

package library

import "syscall"

// Disk returns the size of the filesystem that holds the library and the
// space still free for Kestrel to use, in bytes. Both are 0 if unknown.
func (l *Library) Disk() (total, free int64) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(l.dir, &st); err != nil {
		return 0, 0
	}
	bsize := uint64(st.Bsize)
	return int64(uint64(st.Blocks) * bsize), int64(uint64(st.Bavail) * bsize)
}
