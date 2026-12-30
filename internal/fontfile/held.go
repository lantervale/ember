package fontfile

import "github.com/lantervale/ember/internal/memsize"

// Held is about the bytes of f in memory, not of the file it was read from. sfnt keeps where the
// outline of each glyph starts, and the cmap spelt out, about as long as the file has it.
func (f *Font) Held() int {
	const placeOfOutline = 4

	return memsize.Struct(f) + memsize.Struct(f.Font) + placeOfOutline*(f.NumGlyphs()+1) + f.cmap
}
