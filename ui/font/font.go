package font

import "github.com/lantervale/ember/ui/internal/fontfaces"

// Face is one face of a family: its files, the weights, widths and characters
// it covers, and how it is measured.
type Face = fontfaces.Face

// Source is a file a Face may be drawn from, or an installed font.
type Source = fontfaces.Source

// Feature is an OpenType feature a Face sets.
type Feature = fontfaces.Feature

// Range is the characters from one to another, both in.
type Range = fontfaces.Range

// Palette is a palette of a family's colour fonts under a name of the page's
// own: one of the font's, some of its colours changed.
type Palette = fontfaces.Palette

// PaletteOverride is a colour of a Palette in place of the font's.
type PaletteOverride = fontfaces.PaletteOverride
