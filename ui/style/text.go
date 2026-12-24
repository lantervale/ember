package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// WhiteSpaceKind is what WhiteSpace takes: which spaces and line breaks of a text
// are kept, and whether its lines wrap.
type WhiteSpaceKind = computed.WhiteSpace

// The kinds of white space.
const (
	// WhiteSpaceNormal makes one space of several and wraps the lines.
	WhiteSpaceNormal = computed.Normal
	// WhiteSpaceNoWrap is WhiteSpaceNormal on lines that do not wrap.
	WhiteSpaceNoWrap = computed.NoWrapSpace
	// WhiteSpacePre keeps the spaces and the line breaks, on lines that do not wrap.
	WhiteSpacePre = computed.Pre
	// WhiteSpacePreWrap is WhiteSpacePre on lines that wrap.
	WhiteSpacePreWrap = computed.PreWrap
	// WhiteSpacePreLine keeps the line breaks alone, and wraps the lines.
	WhiteSpacePreLine = computed.PreLine
	// WhiteSpaceBreakSpaces is WhiteSpacePreWrap where a line may break after each
	// space, those at its end taking room.
	WhiteSpaceBreakSpaces = computed.BreakSpaces
)

// WhiteSpaceValue is what WhiteSpace is given: a WhiteSpaceKind, a keyword of the
// cascade, or a late value.
type WhiteSpaceValue interface {
	WhiteSpaceKind | Keyword | *Late[WhiteSpaceKind]
}

// WhiteSpace is which spaces and line breaks of a text are kept, and whether its
// lines wrap.
func WhiteSpace[V WhiteSpaceValue](value V) Group {
	return Group{
		declareFrom("white-space-collapse", value, WhiteSpaceKind.Collapse),
		declareFrom("text-wrap-mode", value, WhiteSpaceKind.Wraps),
		declareFrom("white-space-trim", value, trimmedSpaces),
	}
}

// trimmedSpaces is white-space-trim of a white space: no kind trims any.
func trimmedSpaces(WhiteSpaceKind) string { return "" }

// FontWeightKind is what FontWeight takes: how bold a text is.
type FontWeightKind = values.Weight

// The weights with a name.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// WeightNormal is Weight(400).
	WeightNormal = FontWeightKind{Kind: values.WeightNormal}
	// WeightBold is Weight(700).
	WeightBold = FontWeightKind{Kind: values.WeightBold}
	// WeightBolder is a step over the parent's weight.
	WeightBolder = FontWeightKind{Kind: values.WeightBolder}
	// WeightLighter is a step under the parent's weight.
	WeightLighter = FontWeightKind{Kind: values.WeightLighter}
)

// Weight is a weight by its number, from 1, the thinnest, to 1000.
func Weight(number int) FontWeightKind {
	return FontWeightKind{
		Kind:   values.WeightNumber,
		Number: float32(number),
	}
}

// FontWeightValue is what FontWeight is given: a FontWeightKind, a keyword of the
// cascade, or a late value.
type FontWeightValue interface {
	FontWeightKind | Keyword | *Late[FontWeightKind]
}

// FontWeight is how bold an element's text is, which what it holds inherits.
func FontWeight[V FontWeightValue](value V) Declaration {
	return declare[FontWeightKind]("font-weight", value)
}
