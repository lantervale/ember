package fontfile

import (
	"encoding/binary"

	"golang.org/x/image/font/sfnt"
)

// mostGroups is how many groups of a cmap sfnt reads at most.
const mostGroups = 20000

const (
	tagCmap = 0x636D6170

	// segmented is the format of a cmap subtable that maps groups of characters that follow each
	// other to glyphs that do.
	segmented = 12
	// Where such a subtable has its length and how many groups it holds, and where they start.
	subtableLength = 4
	subtableGroups = 12
	groupsStart    = 16
	groupSize      = 12
)

// largeSubtables are where the segmented cmap subtables of ttf that are too large for sfnt start.
func largeSubtables(ttf []byte) []int64 {
	cmap, start := cmapOf(ttf)
	if len(cmap) < 4 {
		return nil
	}

	var large []int64
	for i := range int(binary.BigEndian.Uint16(cmap[2:])) {
		record := 4 + 8*i
		if record+8 > len(cmap) {
			break
		}
		at := int64(binary.BigEndian.Uint32(cmap[record+4:]))
		if at+groupsStart > int64(len(cmap)) || binary.BigEndian.Uint16(cmap[at:]) != segmented {
			continue
		}

		count := int64(binary.BigEndian.Uint32(cmap[at+subtableGroups:]))
		whole := at+groupsStart+count*groupSize <= int64(len(cmap))
		if count > mostGroups && whole {
			large = append(large, start+at)
		}
	}

	return large
}

// cmapOf is the cmap of ttf and where it starts, nil where it has none that is whole.
func cmapOf(ttf []byte) ([]byte, int64) {
	const directoryStart, recordSize = 12, 16
	if len(ttf) < directoryStart {
		return nil, 0
	}

	for i := range int(binary.BigEndian.Uint16(ttf[4:])) {
		at := directoryStart + recordSize*i
		if at+recordSize > len(ttf) {
			return nil, 0
		}
		if binary.BigEndian.Uint32(ttf[at:]) != tagCmap {
			continue
		}

		start := int64(binary.BigEndian.Uint32(ttf[at+8:]))
		end := start + int64(binary.BigEndian.Uint32(ttf[at+12:]))
		if end > int64(len(ttf)) {
			return nil, 0
		}

		return ttf[start:end], start
	}

	return nil, 0
}

// groups are the groups of a segmented subtable, in the order of their characters: the first
// character of each, its last and the glyph of the first, in 4 bytes each.
type groups []byte

// groupsAt are those of the subtable of ttf that starts at at, whole.
func groupsAt(ttf []byte, at int64) groups {
	count := int64(binary.BigEndian.Uint32(ttf[at+subtableGroups:]))
	start := at + groupsStart

	return groups(ttf[start : start+count*groupSize])
}

// glyph is the glyph of r, 0 for none.
func (g groups) glyph(r rune) sfnt.GlyphIndex {
	char := uint32(r) //nolint:gosec // a negative one is after every group
	low, high := 0, len(g)/groupSize
	for low < high {
		middle := low + (high-low)/2
		group := g[middle*groupSize:]
		first, last := binary.BigEndian.Uint32(group), binary.BigEndian.Uint32(group[4:])

		switch {
		case char < first:
			high = middle
		case char > last:
			low = middle + 1
		default:
			glyph := binary.BigEndian.Uint32(group[8:]) + char - first

			return sfnt.GlyphIndex(glyph) //nolint:gosec // a font has 65,535 glyphs at most
		}
	}

	return 0
}
