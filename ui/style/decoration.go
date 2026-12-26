package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// TextDecorationColor is the colour of the lines TextDecorationLine draws, the text's
// own unless it is given.
//
//go:noinline
func TextDecorationColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("text-decoration-color", value)
}

// TextDecorationStyleKind is what TextDecorationStyle takes: how a line of a text is
// drawn.
type TextDecorationStyleKind = computed.DecorationStyle

// The ways to draw a line of a text.
const (
	TextDecorationSolid  = computed.DecorationSolid
	TextDecorationDouble = computed.DecorationDouble
	TextDecorationDotted = computed.DecorationDotted
	TextDecorationDashed = computed.DecorationDashed
)

// TextDecorationStyleValue is what TextDecorationStyle is given: a
// TextDecorationStyleKind, a keyword of the cascade, or a late value.
type TextDecorationStyleValue interface {
	TextDecorationStyleKind | Keyword | *Late[TextDecorationStyleKind]
}

// TextDecorationStyle is how the lines TextDecorationLine draws are drawn.
//
//go:noinline
func TextDecorationStyle[V TextDecorationStyleValue](value V) Declaration {
	return declare[TextDecorationStyleKind]("text-decoration-style", value)
}

// TextDecorationThicknessWord is a thickness by its name: TextDecorationFromFont.
type TextDecorationThicknessWord = values.Thickness

// TextDecorationFromFont is the thickness the font gives its own lines.
//
//nolint:gochecknoglobals // a constant of a struct type
var TextDecorationFromFont = TextDecorationThicknessWord{FromFont: true}

// TextDecorationThicknessValue is what TextDecorationThickness is given: a Size, Auto
// among them, TextDecorationFromFont, a keyword of the cascade, or a late Size.
type TextDecorationThicknessValue interface {
	Size | TextDecorationThicknessWord | Keyword | *Late[Size]
}

// TextDecorationThickness is how thick the lines TextDecorationLine draws are. A
// percentage is of the size of the font.
//
//go:noinline
func TextDecorationThickness[V TextDecorationThicknessValue](value V) Declaration {
	return declareFrom("text-decoration-thickness", value, thicknessOf)
}

func thicknessOf(size Size) values.Thickness {
	return values.Thickness{Length: size}
}

// TextUnderlineOffset is how far under a text its underline is, from where Auto has
// it, and above that below 0. A percentage is of the size of the font. What the element
// holds inherits it.
//
//go:noinline
func TextUnderlineOffset[V SizeValue](value V) Declaration {
	return declare[Size]("text-underline-offset", value)
}
