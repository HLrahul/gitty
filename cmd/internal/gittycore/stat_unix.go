//go:build !windows

package gittycore

import (
	"os"
	"syscall"
)

// GetFileStats retrieves OS-specific file metadata.
// On Unix-like systems, this pulls the true POSIX Dev, Ino, Uid, and Gid.
func GetFileStats(info os.FileInfo, path string) (dev, ino, uid, gid uint32) {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		dev = uint32(stat.Dev)
		ino = uint32(stat.Ino)
		uid = uint32(stat.Uid)
		gid = uint32(stat.Gid)
	}

	return
}
