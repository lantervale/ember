package shape_test

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/internal/shape"
)

// kernPair is a pair of glyphs of a kern table's format 0 subtable and
// the value it adds between them, in font units.
type kernPair struct {
	left, right uint16
	value       int16
}

// formatZero is a format 0 subtable's pairs, after its header.
func formatZero(pairs []kernPair) []byte {
	out := binary.BigEndian.AppendUint16(nil, uint16(len(pairs)))
	out = append(out, make([]byte, 6)...)
	for _, p := range pairs {
		out = binary.BigEndian.AppendUint16(out, p.left)
		out = binary.BigEndian.AppendUint16(out, p.right)
		out = binary.BigEndian.AppendUint16(out, uint16(p.value))
	}

	return out
}

// microsoftKern is a kern table of version 0, its one horizontal
// subtable of format 0.
func microsoftKern(pairs []kernPair) []byte {
	body := formatZero(pairs)

	out := binary.BigEndian.AppendUint16(nil, 0)
	out = binary.BigEndian.AppendUint16(out, 1)
	out = binary.BigEndian.AppendUint16(out, 0)
	out = binary.BigEndian.AppendUint16(out, uint16(6+len(body)))
	out = binary.BigEndian.AppendUint16(out, 0x0001)

	return append(out, body...)
}

// appleKern is a kern table of version 1.0, as Apple's fonts have it
// (Times), its one horizontal subtable of format 0.
func appleKern(pairs []kernPair) []byte {
	body := formatZero(pairs)

	out := binary.BigEndian.AppendUint32(nil, 0x00010000)
	out = binary.BigEndian.AppendUint32(out, 1)
	out = binary.BigEndian.AppendUint32(out, uint32(8+len(body)))
	out = binary.BigEndian.AppendUint16(out, 0x0000)
	out = binary.BigEndian.AppendUint16(out, 0)

	return append(out, body...)
}

// withTable is the font file ttf with table added under tag.
func withTable(ttf []byte, tag string, table []byte) []byte {
	count := int(binary.BigEndian.Uint16(ttf[4:]))
	head := 12 + 16*(count+1)
	out := make([]byte, head)
	copy(out, ttf[:12])
	binary.BigEndian.PutUint16(out[4:], uint16(count+1))
	shift := uint32(16)
	for i := range count {
		rec := ttf[12+16*i : 28+16*i]
		copy(out[12+16*i:], rec)
		binary.BigEndian.PutUint32(out[12+16*i+8:], binary.BigEndian.Uint32(rec[8:])+shift)
	}
	out = append(out, ttf[12+16*count:]...)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	last := out[12+16*count:]
	copy(last, tag)
	binary.BigEndian.PutUint32(last[8:], uint32(len(out)))
	binary.BigEndian.PutUint32(last[12:], uint32(len(table)))

	return append(out, table...)
}

func TestAKernTableOfEitherVersionKernsItsPairs(t *testing.T) {
	src, err := sfnt.Parse(goregular.TTF)
	require.NoError(t, err)
	var buf sfnt.Buffer
	glyph := func(r rune) uint16 {
		g, err := src.GlyphIndex(&buf, r)
		require.NoError(t, err)
		return uint16(g)
	}
	pairs := []kernPair{{glyph('T'), glyph('e'), -150}, {glyph('A'), glyph('V'), -81}}
	latn := shape.MakeTag("latn")
	plain := shape.Parse(src, goregular.TTF).Plan(latn, "").Shape(run(t, src, "TeAVeT"))

	for name, table := range map[string][]byte{"version 0": microsoftKern(pairs), "version 1.0": appleKern(pairs)} {
		p := shape.Parse(src, withTable(goregular.TTF, "kern", table)).Plan(latn, "")
		assert.True(t, p.KernTable(), "%s: the font kerns by its table", name)
		got := p.Shape(run(t, src, "TeAVeT"))
		require.Len(t, got, 6)
		// HarfBuzz splits a pair's kerning: half the left glyph's advance, the rest the right
		// one's, drawn that much back, so an element's edge between them takes half of it
		assert.Equal(t, plain[0].Advance-75, got[0].Advance, "%s: T before e", name)
		assert.Equal(t, plain[1].Advance-75, got[1].Advance, "%s: e after T", name)
		assert.Equal(t, int32(-75), got[1].XOffset, "%s: e drawn back", name)
		assert.Equal(t, plain[2].Advance-41, got[2].Advance, "%s: A before V, the odd unit its", name)
		assert.Equal(t, plain[3].Advance-40, got[3].Advance, "%s: V after A", name)
		assert.Equal(t, int32(-40), got[3].XOffset, "%s: V drawn back", name)
		for _, i := range []int{4, 5} {
			assert.Equal(t, plain[i].Advance, got[i].Advance, "%s: no pair at %d", name, i)
			assert.Zero(t, got[i].XOffset, "%s: no pair at %d", name, i)
		}
	}
}
