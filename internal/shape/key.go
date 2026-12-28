package shape

import "encoding/binary"

// ofCluster marks a glyph, in the character AppendKey writes for it, as one of the cluster before
// it. endOfRun ends a run and the text before it: no character and no text starts with it.
const (
	ofCluster = 0x80000000
	endOfRun  = 0xFF
)

// AppendKey appends to key what tells run, shaped by one plan between before and after, from
// every other run: its glyphs, the clusters they are of and their characters. The glyphs alone do
// not tell, as every character a font lacks is its glyph 0, though the font may draw it from the
// glyphs of its parts, or as nothing.
func AppendKey(key []byte, run []Glyph, before, after string) []byte {
	for i, g := range run {
		char := uint32(g.Char) //nolint:gosec // a character is never negative
		if i > 0 && g.Cluster == run[i-1].Cluster {
			char |= ofCluster
		}

		key = binary.BigEndian.AppendUint32(key, char)
		key = binary.BigEndian.AppendUint16(key, g.ID)
	}

	key = append(key, endOfRun)
	key = append(key, before...)
	key = append(key, endOfRun)

	return append(key, after...)
}
