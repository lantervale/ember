package style

import "github.com/lantervale/ember/internal/computed"

// OutlineStyleKind is what OutlineStyle takes: how an outline is drawn.
type OutlineStyleKind = computed.BorderStyle

// The styles of an outline.
const (
	OutlineNone = computed.BorderNone
	// OutlineAuto is the ring a browser draws round what has the focus.
	OutlineAuto   = computed.BorderAuto
	OutlineSolid  = computed.BorderSolid
	OutlineDashed = computed.BorderDashed
	OutlineDotted = computed.BorderDotted
	OutlineDouble = computed.BorderDouble
	OutlineGroove = computed.BorderGroove
	OutlineRidge  = computed.BorderRidge
	OutlineInset  = computed.BorderInset
	OutlineOutset = computed.BorderOutset
)

// OutlineStyleValue is what OutlineStyle is given: an OutlineStyleKind, a keyword of
// the cascade, or a late value.
type OutlineStyleValue interface {
	OutlineStyleKind | Keyword | *Late[OutlineStyleKind]
}

// OutlineWidth is the thickness of the line drawn round an element, which takes no
// room; it is only drawn with a style (OutlineStyle).
//
//go:noinline
func OutlineWidth[V BorderWidthValue](value V) Declaration {
	return declareFrom("outline-width", value, borderWidthOf)
}

// OutlineStyle is how an element's outline is drawn.
//
//go:noinline
func OutlineStyle[V OutlineStyleValue](value V) Declaration {
	return declare[OutlineStyleKind]("outline-style", value)
}

// OutlineColor is the colour of an element's outline.
//
//go:noinline
func OutlineColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("outline-color", value)
}

// OutlineOffset is the room between an element's border and its outline, a length;
// below 0 the outline is drawn inside.
//
//go:noinline
func OutlineOffset[V SizeValue](value V) Declaration {
	return declare[Size]("outline-offset", value)
}

// Outline is the line drawn round an element, in one call.
//
//go:noinline
func Outline[W BorderWidthValue, S OutlineStyleValue, C ColorValue](width W, kind S, colour C) Group {
	return Group{
		OutlineColor(colour),
		OutlineStyle(kind),
		OutlineWidth(width),
	}
}
