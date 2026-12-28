package values

import "github.com/lantervale/ember/internal/computed"

// FontStyle is font-style as declared: upright, italic, or oblique, with the
// angle written beside it or nil for none.
type FontStyle struct {
	Italic  bool
	Oblique bool
	Angle   *Dim
}

// OverflowWrap is overflow-wrap as declared: whether a word too long for its line
// is cut, and whether that counts in the narrowest width.
type OverflowWrap struct {
	BreakWord bool
	Anywhere  bool
}

// Indent is text-indent as declared: its length and its keywords.
type Indent struct {
	Length   Size
	Hanging  bool
	EachLine bool
}

// Vertical is vertical-align as declared: a keyword, or the length it raises
// the box by, align then AlignLength.
type Vertical struct {
	Align computed.VerticalAlign
	Shift Size
}
