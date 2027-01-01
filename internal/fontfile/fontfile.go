// Package fontfile parses the files of TrueType and OpenType fonts, those too that sfnt refuses
// for the size of their cmap, as macOS's Songti TC.
package fontfile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"golang.org/x/image/font/sfnt"
)

// Font is a parsed font. It finds the glyph of a character itself where the font's cmap is too
// large for sfnt.
type Font struct {
	*sfnt.Font

	// groups are those of such a cmap, as they stand in the file, nil for any other font.
	groups groups
	// cmap is how long the file's cmap is, 0 for one of such groups (Held).
	cmap int
}

// Parse parses ttf, the bytes of a font file, which it keeps and does not copy.
func Parse(ttf []byte) (*Font, error) {
	parsed, err := sfnt.Parse(ttf)
	if err == nil {
		cmap, _ := cmapOf(ttf)

		return &Font{Font: parsed, cmap: len(cmap)}, nil
	}

	large := largeSubtables(ttf)
	if len(large) == 0 {
		return nil, fmt.Errorf("reading a font: %w", err)
	}

	parsed, err = sfnt.ParseReaderAt(emptied{file: bytes.NewReader(ttf), subtables: large})
	if err != nil {
		return nil, fmt.Errorf("reading a font of a large cmap: %w", err)
	}

	return &Font{Font: parsed, groups: groupsAt(ttf, large[0])}, nil
}

// LargeCmap reports whether the font's cmap is too large for sfnt: a font.Face made of it
// (opentype.NewFace) finds no character's glyph, and its glyphs are drawn by their index.
func (f *Font) LargeCmap() bool { return f.groups != nil }

// GlyphIndex is sfnt.Font's.
func (f *Font) GlyphIndex(b *sfnt.Buffer, r rune) (sfnt.GlyphIndex, error) {
	if f.groups != nil {
		return f.groups.glyph(r), nil
	}

	return f.Font.GlyphIndex(b, r) //nolint:wrapcheck // it stands for sfnt's
}

// emptied is a font file whose large cmap subtables read as holding no group, which sfnt takes.
type emptied struct {
	file      io.ReaderAt
	subtables []int64
}

func (e emptied) ReadAt(p []byte, off int64) (int, error) {
	n, err := e.file.ReadAt(p, off)

	for _, at := range e.subtables {
		overlay(p[:n], off, at+subtableLength, groupsStart)
		overlay(p[:n], off, at+subtableGroups, 0)
	}

	return n, err //nolint:wrapcheck // an io.ReaderAt gives io.EOF as it is
}

// overlay writes in p, read at off of a file, what it holds of the number value at at.
func overlay(p []byte, off, at int64, value uint32) {
	var written [4]byte
	binary.BigEndian.PutUint32(written[:], value)

	for i, b := range written {
		place := at + int64(i) - off
		if place >= 0 && place < int64(len(p)) {
			p[place] = b
		}
	}
}
