//go:build darwin || linux

package fonts

import (
	"os"
	"syscall"
)

// readOnlyDisk is the flag of a disk that cannot be written, in what the system says of
// it: MNT_RDONLY on macOS, ST_RDONLY on Linux.
const readOnlyDisk = 0x1

// fileBytes is the file at path. On a disk that cannot be written, as the one macOS keeps
// its fonts on, it is mapped into memory, read only: the system reads only the pages a
// font's tables take, as they are read, and every set drawing with it shares them. On any
// other it is copied, since reading a mapped file that another program cut short stops this one.
func fileBytes(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if !onReadOnlyDisk(f) {
		return os.ReadFile(path)
	}

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := int(info.Size())
	if size == 0 {
		return nil, nil
	}

	return syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
}

// onReadOnlyDisk reports whether f is on a disk that cannot be written, false where the
// system does not say.
func onReadOnlyDisk(f *os.File) bool {
	var disk syscall.Statfs_t
	if err := syscall.Fstatfs(int(f.Fd()), &disk); err != nil {
		return false
	}

	return disk.Flags&readOnlyDisk != 0
}
