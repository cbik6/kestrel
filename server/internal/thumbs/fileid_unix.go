//go:build unix

package thumbs

import (
	"io/fs"
	"strconv"
	"syscall"
)

// fileID identifies a file by device and inode, which stay the same when it
// is renamed or moved within the library.
func fileID(rel string, info fs.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return rel
	}
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10)
}
