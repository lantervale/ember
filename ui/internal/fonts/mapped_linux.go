package fonts

import (
	"os"
	"path/filepath"
	"syscall"
)

// staysWhole reports whether no program of the user can cut f short: it is on a disk that
// cannot be written, or it is root's, as the fonts a package brings. A package manager
// gives a new version of one in a file of its own, and what is mapped stays.
func staysWhole(f *os.File) bool {
	if diskOf(f).Flags&readOnlyDisk != 0 {
		return true
	}

	path := f.Name()

	return isRoots(path) && isRoots(filepath.Dir(path))
}

// isRoots reports whether path belongs to root and is not ours to write.
func isRoots(path string) bool {
	var info syscall.Stat_t
	if err := syscall.Stat(path, &info); err != nil || info.Uid != 0 {
		return false
	}
	const toWrite = 2

	return syscall.Access(path, toWrite) != nil
}
