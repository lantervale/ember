package fonts

import (
	"math"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// localDisk is the flag of a disk of this computer, MNT_LOCAL: no other one writes it.
const localDisk = 0x1000

// staysWhole reports whether no program can cut f short: it is on a disk of this computer
// that cannot be written, as the one macOS keeps its own fonts on.
func staysWhole(f *os.File) bool {
	const both = readOnlyDisk | localDisk

	return diskOf(f).Flags&both == both
}

// mapFont is the font of those tables of file, a collection or a font with tables to leave
// out, as a file of its own: the font's directory in memory of ours, and file mapped right
// behind it, so every reader of fonts takes it for one. It reports false where file may be cut short, or does
// not hold the tables whole.
func mapFont(file *os.File, version uint32, tables []tableRecord) ([]byte, bool) {
	info, err := file.Stat()
	if err != nil || !staysWhole(file) {
		return nil, false
	}

	page := os.Getpagesize()
	front := (int(directorySize(tables)) + page - 1) / page * page
	size := int(info.Size())
	if size == 0 || front+size > math.MaxUint32 {
		return nil, false
	}

	placed := make([]tableRecord, len(tables))
	for i, t := range tables {
		if int(t.offset)+int(t.length) > size {
			return nil, false
		}
		placed[i] = tableRecord{tag: t.tag, offset: uint32(front) + t.offset, length: t.length} //nolint:gosec // whole fits
	}

	ttf, err := mapBehind(file, front, size)
	if err != nil {
		return nil, false
	}
	writeDirectory(ttf, version, placed)

	return ttf, true
}

// mapBehind is front bytes of memory, whole pages of it, with the size bytes of file
// mapped behind them, read only.
func mapBehind(file *os.File, front, size int) ([]byte, error) {
	length := uintptr(front + size)
	start, err := unix.MmapPtr(-1, 0, nil, length, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE)
	if err != nil {
		return nil, err
	}

	behind := unsafe.Add(start, front)
	_, err = unix.MmapPtr(int(file.Fd()), 0, behind, uintptr(size), unix.PROT_READ, unix.MAP_SHARED|unix.MAP_FIXED)
	if err != nil {
		_ = unix.MunmapPtr(start, length)

		return nil, err
	}

	return unsafe.Slice((*byte)(start), front+size), nil
}
