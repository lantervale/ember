// Package fontfile parses the files of TrueType and OpenType fonts, those too that sfnt refuses
// for the size of their cmap, as macOS's Songti TC, or for their kern, as its Baskerville.
package fontfile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"slices"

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
	cmap, _ := tableOf(ttf, tagCmap)
	named := namedUnicode(ttf)

	parsed, err := parse(ttf, named)
	if err == nil {
		return &Font{Font: parsed, cmap: len(cmap)}, nil
	}

	large := largeSubtables(ttf)
	changes := slices.Concat(named, withoutKern(ttf))
	for _, at := range large {
		changes = append(changes, number{at: at + subtableLength, value: groupsStart}, number{at: at + subtableGroups})
	}
	if len(changes) == 0 {
		return nil, err
	}

	parsed, err = parse(ttf, changes)
	if err != nil {
		return nil, err
	}
	if len(large) == 0 {
		return &Font{Font: parsed, cmap: len(cmap)}, nil
	}

	return &Font{Font: parsed, groups: groupsAt(ttf, large[0])}, nil
}

// parse has sfnt parse ttf, its numbers at changes read as those.
func parse(ttf []byte, changes []number) (*sfnt.Font, error) {
	var parsed *sfnt.Font
	var err error
	if len(changes) == 0 {
		parsed, err = sfnt.Parse(ttf)
	} else {
		parsed, err = sfnt.ParseReaderAt(changed{file: bytes.NewReader(ttf), numbers: changes})
	}
	if err != nil {
		return nil, fmt.Errorf("reading a font: %w", err)
	}

	return parsed, nil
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

// number is a number of 4 bytes of a file, at at, read as value.
type number struct {
	at    int64
	value uint32
}

// changed is a font file some numbers of which read as others: what sfnt refuses or passes over
// in it is shown to it in a way it takes.
type changed struct {
	file    io.ReaderAt
	numbers []number
}

func (c changed) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.file.ReadAt(p, off)

	for _, number := range c.numbers {
		number.overlay(p[:n], off)
	}

	return n, err //nolint:wrapcheck // an io.ReaderAt gives io.EOF as it is
}

// overlay writes in p, read at off of a file, what it holds of the number.
func (c number) overlay(p []byte, off int64) {
	var written [4]byte
	binary.BigEndian.PutUint32(written[:], c.value)

	for i, b := range written {
		place := c.at + int64(i) - off
		if place >= 0 && place < int64(len(p)) {
			p[place] = b
		}
	}
}
