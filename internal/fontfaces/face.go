// Package fontfaces is what an @font-face rule says of a family's face,
// without its text.
package fontfaces

import "github.com/lantervale/ember/internal/computed"

// Face is an @font-face rule: a family's face for a weight, or the
// weights from Weight to WeightMax a variable font covers, and a style,
// drawing the characters of Ranges, all of them when it has none. Src
// is the first of Sources ui reads that names a file: a path in the
// sheet's file system, or an address when the sheet has one (From).
type Face struct {
	Family  string
	Src     string
	Sources []Source
	Weight  int
	// WeightMax is Weight unless font-weight gives two.
	WeightMax int
	// AutoWeight is a face whose font-weight is auto, as one that gives
	// none: normal, or a variable font's own weights.
	AutoWeight bool
	Italic     bool
	// Display is font-display's word, auto without one.
	Display string
	Ranges  []Range
	// Stretch is the width the face is of, as a percentage of the
	// normal one, or the widths from Stretch to StretchMax a variable
	// font covers.
	Stretch, StretchMax float32
	// AutoStretch is a face whose font-stretch is auto, as one that gives
	// none: normal, or a variable font's own widths.
	AutoStretch bool
	// SizeAdjust scales the face's glyphs and metrics, 1 without
	// size-adjust.
	SizeAdjust float32
	// Ascent, Descent and LineGap are the face's metrics as fractions of
	// the font size that override its own, negative for its own.
	Ascent, Descent, LineGap float32
	// Features are font-feature-settings' features, in order.
	Features []Feature
	// From is the address of the sheet the rule is in, "" for a sheet
	// that says none.
	From string
}

// Source is one entry of an @font-face's src list: a file at URL,
// resolved from the sheet as its url()s are, or the installed font
// Local names, with the format() and tech() the entry gives, and how the
// url() asks for its file.
type Source struct {
	URL       string
	Modifiers computed.RequestModifiers
	Local     string
	Format    string
	Tech      []string
}

// Feature is an OpenType feature an @font-face turns on, off (0)
// or to one of its alternates.
type Feature struct {
	Tag   string
	Value int
}

// Range is the characters from Lo to Hi.
type Range struct{ Lo, Hi rune }

// Initial is a face that gives no descriptor.
func Initial() Face {
	return Face{
		Weight:      400,
		WeightMax:   400,
		AutoWeight:  true,
		Display:     "auto",
		Stretch:     100,
		StretchMax:  100,
		AutoStretch: true,
		SizeAdjust:  1,
		Ascent:      -1,
		Descent:     -1,
		LineGap:     -1,
	}
}
