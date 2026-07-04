//go:build windows

package gittycore

import (
	"os"
	"syscall"
)

// GetFileStats retrieves OS-specific file metadata.
// On Windows, it gets the VolumeSerialNumber for Dev and FileIndex for Ino.
// Uid and Gid don't map directly to POSIX uint32, so they remain 0.
func GetFileStats(info os.FileInfo, path string) (dev, ino, uid, gid uint32) {
	path16, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return
	}

	// Open file handle with FILE_FLAG_BACKUP_SEMANTICS to support directories
	handle, err := syscall.CreateFile(
		path16,
		0, // 0 access is enough for querying metadata
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return
	}

	defer syscall.CloseHandle(handle)

	var fileInfo syscall.ByHandleFileInformation
	err = syscall.GetFileInformationByHandle(handle, &fileInfo)
	if err == nil {
		dev = fileInfo.VolumeSerialNumber
		// The FileIndex is 64-bit, but Git index format expects 32-bit for Ino. 
		// We use the lower 32 bits (which is common for these conversions).
		ino = fileInfo.FileIndexLow
	}

	return dev, ino, 0, 0
}
