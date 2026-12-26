package style

import "github.com/lantervale/ember/internal/computed"

// WordBreakKind is what WordBreak takes: where a line may break inside a word.
type WordBreakKind = computed.WordBreak

// The places a line may break inside a word.
const (
	WordBreakNormal = computed.WordBreakNormal
	// WordBreakAll is between any two letters.
	WordBreakAll = computed.BreakAll
	// WordBreakKeepAll is nowhere, between ideographs neither.
	WordBreakKeepAll = computed.KeepAll
)

// WordBreakValue is what WordBreak is given: a WordBreakKind, a keyword of the
// cascade, or a late value.
type WordBreakValue interface {
	WordBreakKind | Keyword | *Late[WordBreakKind]
}

// WordBreak is where the lines of a text may break inside its words, which what the
// element holds inherits. OverflowWrap breaks only a word too long for its line.
//
//go:noinline
func WordBreak[V WordBreakValue](value V) Declaration {
	return declare[WordBreakKind]("word-break", value)
}

// FontKerningKind is what FontKerning takes: whether letters are drawn as close as
// their font says of each two.
type FontKerningKind = computed.FontKerning

// Whether letters are drawn as close as their font says.
const (
	FontKerningAuto   = computed.KerningAuto
	FontKerningNormal = computed.KerningNormal
	FontKerningNone   = computed.KerningNone
)

// FontKerningValue is what FontKerning is given: a FontKerningKind, a keyword of the
// cascade, or a late value.
type FontKerningValue interface {
	FontKerningKind | Keyword | *Late[FontKerningKind]
}

// FontKerning is whether the letters of a text are drawn as close as their font says of
// each two, which what the element holds inherits.
//
//go:noinline
func FontKerning[V FontKerningValue](value V) Declaration {
	return declare[FontKerningKind](computed.PropKerning, value)
}

// DirectionKind is what Direction takes: which way a text is read.
type DirectionKind = computed.Direction

// The ways a text is read.
const (
	DirectionLTR = computed.LTR
	DirectionRTL = computed.RTL
)

// DirectionValue is what Direction is given: a DirectionKind, a keyword of the
// cascade, or a late value.
type DirectionValue interface {
	DirectionKind | Keyword | *Late[DirectionKind]
}

// Direction is which way the text of an element is read, and which side its lines, its
// columns and its flex rows start from. What it holds inherits it.
//
//go:noinline
func Direction[V DirectionValue](value V) Declaration {
	return declare[DirectionKind](computed.PropDirection, value)
}

// UnicodeBidiKind is what UnicodeBidi takes: how a text read one way stands in a text
// read the other.
type UnicodeBidiKind = computed.UnicodeBidi

// The ways a text stands in another.
const (
	UnicodeBidiNormal = computed.BidiNormal
	UnicodeBidiEmbed  = computed.BidiEmbed
	// UnicodeBidiIsolate keeps the order of the text round it out of its own.
	UnicodeBidiIsolate = computed.BidiIsolate
	// UnicodeBidiOverride draws its letters in the order of its Direction, whatever
	// they are.
	UnicodeBidiOverride        = computed.BidiOverride
	UnicodeBidiIsolateOverride = computed.BidiIsolateOverride
	// UnicodeBidiPlaintext reads each paragraph the way its first letter is.
	UnicodeBidiPlaintext = computed.BidiPlaintext
)

// UnicodeBidiValue is what UnicodeBidi is given: a UnicodeBidiKind, a keyword of the
// cascade, or a late value.
type UnicodeBidiValue interface {
	UnicodeBidiKind | Keyword | *Late[UnicodeBidiKind]
}

// UnicodeBidi is how the text of an element stands in the text round it, where one is
// read from the left and the other from the right.
//
//go:noinline
func UnicodeBidi[V UnicodeBidiValue](value V) Declaration {
	return declare[UnicodeBidiKind]("unicode-bidi", value)
}
