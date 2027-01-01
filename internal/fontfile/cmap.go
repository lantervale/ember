package fontfile

import (
	"encoding/binary"

	"golang.org/x/image/font/sfnt"
)

// mostGroups is how many groups of a cmap sfnt reads at most.
const mostGroups = 20000

const (
	tagCmap = 0x636D6170
	tagKern = 0x6B65726E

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
	cmap, start := tableOf(ttf, tagCmap)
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

// namedUnicode has the Unicode subtables of ttf's cmap read as of an encoding that sfnt knows,
// where it knows none of those: it would find characters by the Mac's own subtable, as in
// macOS's Zapfino, whose é is another glyph there.
func namedUnicode(ttf []byte) []number {
	const (
		unicode, windows = 0, 3
		// Unicode's encodings of the first plane alone: of 1.0, 1.1 and ISO 10646, then of 2.0.
		lastOld, firstPlane, full = 2, 3, 4
	)
	cmap, start := tableOf(ttf, tagCmap)
	if len(cmap) < 4 {
		return nil
	}

	var old []number
	for i := range int(binary.BigEndian.Uint16(cmap[2:])) {
		record := 4 + 8*i
		if record+8 > len(cmap) {
			break
		}
		platform, encoding := binary.BigEndian.Uint16(cmap[record:]), binary.BigEndian.Uint16(cmap[record+2:])
		switch {
		case platform == windows, platform == unicode && (encoding == firstPlane || encoding == full):
			return nil
		case platform == unicode && encoding <= lastOld:
			old = append(old, number{at: start + int64(record), value: unicode<<16 | firstPlane})
		}
	}

	return old
}

// withoutKern has ttf read as of no kern, which shape reads by itself.
func withoutKern(ttf []byte) []number {
	record, ok := recordOf(ttf, tagKern)
	if !ok {
		return nil
	}

	return []number{{at: int64(record) + recordLength}}
}

// Where a font's table directory has its records, how long one is, and where it has the
// table's place and its length.
const (
	directoryStart = 12
	recordSize     = 16
	recordPlace    = 8
	recordLength   = 12
)

// recordOf is where the directory of ttf has the record of the table called tag.
func recordOf(ttf []byte, tag uint32) (int, bool) {
	if len(ttf) < directoryStart {
		return 0, false
	}

	for i := range int(binary.BigEndian.Uint16(ttf[4:])) {
		at := directoryStart + recordSize*i
		if at+recordSize > len(ttf) {
			return 0, false
		}
		if binary.BigEndian.Uint32(ttf[at:]) == tag {
			return at, true
		}
	}

	return 0, false
}

// tableOf is the table of ttf called tag and where it starts, nil where it has none that is whole.
func tableOf(ttf []byte, tag uint32) ([]byte, int64) {
	record, ok := recordOf(ttf, tag)
	if !ok {
		return nil, 0
	}

	start := int64(binary.BigEndian.Uint32(ttf[record+recordPlace:]))
	end := start + int64(binary.BigEndian.Uint32(ttf[record+recordLength:]))
	if end > int64(len(ttf)) {
		return nil, 0
	}

	return ttf[start:end], start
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
