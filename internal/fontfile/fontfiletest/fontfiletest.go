// Package fontfiletest makes the fonts the tests of large cmaps need.
package fontfiletest

import (
	"encoding/binary"
	"slices"

	"golang.org/x/image/font/gofont/goregular"
)

// First is the first character of a LargeCmap font, and the next ones are two apart. Each has a
// group of its own.
const First = 'A'

// Glyphs is how many glyphs those characters share: the first has glyph 1, the one after 2, and
// after Glyphs of them glyph 1 again.
const Glyphs = 200

// LargeCmap is Go Regular with a cmap of count groups.
func LargeCmap(count int) []byte {
	cmap := subtable(count)
	ttf := slices.Clone(goregular.TTF)
	for len(ttf)%4 != 0 {
		ttf = append(ttf, 0)
	}
	start := len(ttf)
	ttf = append(ttf, cmap...)

	for i := range int(binary.BigEndian.Uint16(ttf[4:])) {
		record := ttf[12+16*i:]
		if string(record[:4]) == "cmap" {
			binary.BigEndian.PutUint32(record[8:], uint32(start))      //nolint:gosec // a small file
			binary.BigEndian.PutUint32(record[12:], uint32(len(cmap))) //nolint:gosec // a small file
		}
	}

	return ttf
}

// subtable is a cmap of one segmented subtable of count groups.
func subtable(count int) []byte {
	const unicode, full, segmented, start, header, groupSize = 0, 4, 12, 12, 16, 12
	put16, put32 := binary.BigEndian.AppendUint16, binary.BigEndian.AppendUint32

	cmap := put16(nil, 0)
	cmap = put16(cmap, 1)
	cmap = put16(cmap, unicode)
	cmap = put16(cmap, full)
	cmap = put32(cmap, start)

	cmap = put16(cmap, segmented)
	cmap = put16(cmap, 0)
	cmap = put32(cmap, uint32(header+groupSize*count)) //nolint:gosec // a small file
	cmap = put32(cmap, 0)
	cmap = put32(cmap, uint32(count)) //nolint:gosec // a small file
	for i := range count {
		char := uint32(First + 2*i)
		cmap = put32(cmap, char)
		cmap = put32(cmap, char)
		cmap = put32(cmap, uint32(1+i%Glyphs))
	}

	return cmap
}
