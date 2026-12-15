//go:build darwin || linux

package fonts

import (
	"os"
	"syscall"
)

// mapFile is the file at path mapped into memory, read only: the system
// reads only the pages a font's tables take, as they are read, and every
// set drawing with it shares them. An empty file is read as one.
func mapFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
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
