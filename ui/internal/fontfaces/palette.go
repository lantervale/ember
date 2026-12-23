package fontfaces

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/values"
)

// Palette is an @font-palette-values rule: a palette of the colour fonts of
// Families, which font-palette names. It is the font's own at Base, or its first
// for a light or a dark background, with the entries of Overrides changed.
type Palette struct {
	Name     string
	Families []string
	// Base is the font's palette it starts from, 0 for the first.
	Base        int
	Light, Dark bool
	Overrides   []PaletteOverride
}

// PaletteOverride is a palette entry's colour in place of the font's.
type PaletteOverride struct {
	Index int
	Color values.Color
}

// For reports whether the palette is one of family's.
func (p Palette) For(family string) bool {
	return slices.ContainsFunc(p.Families, func(name string) bool { return strings.EqualFold(name, family) })
}
