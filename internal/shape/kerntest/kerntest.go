// Package kerntest makes fonts with a kern table, for the tests of those
// that shape, measure and draw with one.
package kerntest

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"slices"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// Pair is a pair of glyphs of a kern table's format 0 subtable and
// the value it adds between them, in font units.
type Pair struct {
	Left, Right uint16
	Value       int16
}

// formatZero is a format 0 subtable's pairs, after its header.
func formatZero(pairs []Pair) []byte {
	out := binary.BigEndian.AppendUint16(nil, uint16(len(pairs))) //nolint:gosec // a test's few pairs
	out = append(out, make([]byte, 6)...)
	for _, p := range pairs {
		out = binary.BigEndian.AppendUint16(out, p.Left)
		out = binary.BigEndian.AppendUint16(out, p.Right)
		out = binary.BigEndian.AppendUint16(out, uint16(p.Value)) //nolint:gosec // a signed 16-bit field
	}

	return out
}

// Microsoft is a kern table of version 0, each of its horizontal
// subtables of format 0.
func Microsoft(subtables ...[]Pair) []byte {
	out := binary.BigEndian.AppendUint16(nil, 0)
	out = binary.BigEndian.AppendUint16(out, uint16(len(subtables))) //nolint:gosec // a test's few subtables

	for _, pairs := range subtables {
		body := formatZero(pairs)
		out = binary.BigEndian.AppendUint16(out, 0)
		out = binary.BigEndian.AppendUint16(out, uint16(6+len(body))) //nolint:gosec // a test's few pairs
		out = binary.BigEndian.AppendUint16(out, 0x0001)
		out = append(out, body...)
	}

	return out
}

// Apple is a kern table of version 1.0, as Apple's fonts have it
// (Times), each of its horizontal subtables of format 0.
func Apple(subtables ...[]Pair) []byte {
	out := binary.BigEndian.AppendUint32(nil, 0x00010000)
	out = binary.BigEndian.AppendUint32(out, uint32(len(subtables))) //nolint:gosec // a test's few subtables

	for _, pairs := range subtables {
		body := formatZero(pairs)
		out = binary.BigEndian.AppendUint32(out, uint32(8+len(body))) //nolint:gosec // a test's few pairs
		out = binary.BigEndian.AppendUint16(out, 0x0000)
		out = binary.BigEndian.AppendUint16(out, 0)
		out = append(out, body...)
	}

	return out
}

// With is the font file ttf with table added as its kern table.
func With(ttf, table []byte) []byte {
	const header, record = 12, 16

	count := int(binary.BigEndian.Uint16(ttf[4:]))
	body := header + record*count

	padded := slices.Clone(ttf)
	for len(padded)%4 != 0 {
		padded = append(padded, 0)
	}

	kern := binary.BigEndian.AppendUint32([]byte("kern"), 0)
	kern = binary.BigEndian.AppendUint32(kern, uint32(len(padded)+record)) //nolint:gosec // a font's length
	kern = binary.BigEndian.AppendUint32(kern, uint32(len(table)))         //nolint:gosec // a table's length

	records := [][]byte{kern}
	for i := range count {
		moved := slices.Clone(ttf[header+record*i : header+record*(i+1)])
		offset := binary.BigEndian.Uint32(moved[8:])
		binary.BigEndian.PutUint32(moved[8:], offset+record)
		records = append(records, moved)
	}
	slices.SortFunc(records, func(a, b []byte) int {
		return bytes.Compare(a[:4], b[:4])
	})

	out := slices.Clone(ttf[:header])
	binary.BigEndian.PutUint16(out[4:], uint16(count+1)) //nolint:gosec // a font's few tables
	out = append(out, bytes.Join(records, nil)...)
	out = append(out, padded[body:]...)

	return append(out, table...)
}

// Latin is Go Regular with an Apple kern table of pairs, each two letters.
func Latin(pairs map[string]int16) ([]byte, error) {
	src, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}

	var buf sfnt.Buffer
	var table []Pair
	for letters, value := range pairs {
		left, leftErr := src.GlyphIndex(&buf, rune(letters[0]))
		right, rightErr := src.GlyphIndex(&buf, rune(letters[1]))
		if err = errors.Join(leftErr, rightErr); err != nil {
			return nil, err
		}

		table = append(table, Pair{Left: uint16(left), Right: uint16(right), Value: value})
	}
	slices.SortFunc(table, func(a, b Pair) int {
		return cmp.Or(cmp.Compare(a.Left, b.Left), cmp.Compare(a.Right, b.Right))
	})

	return With(goregular.TTF, Apple(table)), nil
}
