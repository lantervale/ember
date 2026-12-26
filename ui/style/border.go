package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// BorderWidthWord is a border's width by its name, one of the three every page
// shares.
type BorderWidthWord = values.Width

// The widths with a name: 1, 3 and 5 pixels.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	BorderThin   = namedBorderWidth(1)
	BorderMedium = namedBorderWidth(3)
	BorderThick  = namedBorderWidth(5)
)

func namedBorderWidth(pixels float32) BorderWidthWord {
	return BorderWidthWord{
		Named:  true,
		Pixels: pixels,
	}
}

// BorderWidthValue is what a border's width is given: a Size, a BorderWidthWord, a
// keyword of the cascade, or a late Size.
type BorderWidthValue interface {
	Size | BorderWidthWord | Keyword | *Late[Size]
}

// BorderTopWidth is the thickness of an element's top border, which is only drawn
// with a style (BorderTopStyle). It is a length of 0 or more, never a percentage.
//
//go:noinline
func BorderTopWidth[V BorderWidthValue](value V) Declaration {
	return declareFrom("border-top-width", value, borderWidthOf)
}

// BorderRightWidth is BorderTopWidth on the right.
//
//go:noinline
func BorderRightWidth[V BorderWidthValue](value V) Declaration {
	return declareFrom("border-right-width", value, borderWidthOf)
}

// BorderBottomWidth is BorderTopWidth at the bottom.
//
//go:noinline
func BorderBottomWidth[V BorderWidthValue](value V) Declaration {
	return declareFrom("border-bottom-width", value, borderWidthOf)
}

// BorderLeftWidth is BorderTopWidth on the left.
//
//go:noinline
func BorderLeftWidth[V BorderWidthValue](value V) Declaration {
	return declareFrom("border-left-width", value, borderWidthOf)
}

// BorderWidth is the same thickness on the four sides.
//
//go:noinline
func BorderWidth[V BorderWidthValue](all V) Group {
	return Group{
		BorderTopWidth(all),
		BorderRightWidth(all),
		BorderBottomWidth(all),
		BorderLeftWidth(all),
	}
}

// borderWidthOf is the border width of a length.
func borderWidthOf(size Size) values.Width {
	return values.Width{Length: size}
}

// BorderStyleKind is what BorderTopStyle takes: how a border is drawn.
type BorderStyleKind = values.BorderStyle

// The styles of a border. BorderHidden draws nothing, as BorderNone, and wins over
// the other borders where those of a table are collapsed.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	BorderNone   = BorderStyleKind{Style: computed.BorderNone}
	BorderHidden = BorderStyleKind{Style: computed.BorderNone, Hidden: true}
	BorderSolid  = BorderStyleKind{Style: computed.BorderSolid}
	BorderDashed = BorderStyleKind{Style: computed.BorderDashed}
	BorderDotted = BorderStyleKind{Style: computed.BorderDotted}
	BorderDouble = BorderStyleKind{Style: computed.BorderDouble}
	BorderGroove = BorderStyleKind{Style: computed.BorderGroove}
	BorderRidge  = BorderStyleKind{Style: computed.BorderRidge}
	BorderInset  = BorderStyleKind{Style: computed.BorderInset}
	BorderOutset = BorderStyleKind{Style: computed.BorderOutset}
)

// BorderStyleValue is what a border's style is given: a BorderStyleKind, a keyword of
// the cascade, or a late value.
type BorderStyleValue interface {
	BorderStyleKind | Keyword | *Late[BorderStyleKind]
}

// BorderTopStyle is how an element's top border is drawn.
//
//go:noinline
func BorderTopStyle[V BorderStyleValue](value V) Declaration {
	return declare[BorderStyleKind]("border-top-style", value)
}

// BorderRightStyle is BorderTopStyle on the right.
//
//go:noinline
func BorderRightStyle[V BorderStyleValue](value V) Declaration {
	return declare[BorderStyleKind]("border-right-style", value)
}

// BorderBottomStyle is BorderTopStyle at the bottom.
//
//go:noinline
func BorderBottomStyle[V BorderStyleValue](value V) Declaration {
	return declare[BorderStyleKind]("border-bottom-style", value)
}

// BorderLeftStyle is BorderTopStyle on the left.
//
//go:noinline
func BorderLeftStyle[V BorderStyleValue](value V) Declaration {
	return declare[BorderStyleKind]("border-left-style", value)
}

// BorderStyle is the same style on the four sides.
//
//go:noinline
func BorderStyle[V BorderStyleValue](all V) Group {
	return Group{
		BorderTopStyle(all),
		BorderRightStyle(all),
		BorderBottomStyle(all),
		BorderLeftStyle(all),
	}
}

// BorderTopColor is the colour of an element's top border, CurrentColor unless
// given.
//
//go:noinline
func BorderTopColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-top-color", value)
}

// BorderRightColor is BorderTopColor on the right.
//
//go:noinline
func BorderRightColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-right-color", value)
}

// BorderBottomColor is BorderTopColor at the bottom.
//
//go:noinline
func BorderBottomColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-bottom-color", value)
}

// BorderLeftColor is BorderTopColor on the left.
//
//go:noinline
func BorderLeftColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-left-color", value)
}

// BorderColor is the same colour on the four sides.
//
//go:noinline
func BorderColor[V ColorValue](all V) Group {
	return Group{
		BorderTopColor(all),
		BorderRightColor(all),
		BorderBottomColor(all),
		BorderLeftColor(all),
	}
}

// BorderCollapseKind is what BorderCollapse takes: whether the cells of a table
// share their borders. It is made by name: BorderSeparate, BorderCollapsed.
type BorderCollapseKind struct {
	collapsed bool
}

// The borders of a table's cells: each its own, or one between two cells.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	BorderSeparate  = BorderCollapseKind{}
	BorderCollapsed = BorderCollapseKind{collapsed: true}
)

// BorderCollapseValue is what BorderCollapse is given: a BorderCollapseKind, a
// keyword of the cascade, or a late value.
type BorderCollapseValue interface {
	BorderCollapseKind | Keyword | *Late[BorderCollapseKind]
}

// BorderCollapse is whether the cells of a table share their borders.
//
//go:noinline
func BorderCollapse[V BorderCollapseValue](value V) Declaration {
	return declareFrom("border-collapse", value, bordersCollapse)
}

// bordersCollapse is the engine's value of kind: whether the cells share a border.
func bordersCollapse(kind BorderCollapseKind) bool {
	return kind.collapsed
}

// BorderSpacing is the room between the cells of a table whose borders are apart,
// the same across and down: a length of 0 or more, never a percentage.
//
//go:noinline
func BorderSpacing[V SizeValue](all V) Declaration {
	return declareFrom("border-spacing", all, evenSpacing)
}

// BorderSpacingXY is BorderSpacing with a room across, between two columns, and one
// down, between two rows.
//
//go:noinline
func BorderSpacingXY(across, down Size) Declaration {
	spacing := values.BorderSpacing{across, down}

	return declare[values.BorderSpacing]("border-spacing", spacing)
}

func evenSpacing(size Size) values.BorderSpacing {
	return values.BorderSpacing{size, size}
}

// Border is the border of the four sides in one call: its thickness, how it is drawn
// and its colour. It takes the place of a border's picture (BorderImageSource) and
// of how it is cut and laid out, as CSS's border does.
//
//go:noinline
func Border[W BorderWidthValue, S BorderStyleValue, C ColorValue](width W, kind S, colour C) Group {
	return slices.Concat(
		BorderWidth(width),
		BorderStyle(kind),
		BorderColor(colour),
		noBorderImage(),
	)
}

// noBorderImage is a border without a picture, and what says how a picture is cut
// and laid out as it is at first.
func noBorderImage() Group {
	return Group{
		BorderImageSource(NoImage),
		declare[values.ImageSlice]("border-image-slice", Initial),
		declare[[4]values.ImageWidth]("border-image-width", Initial),
		declare[[4]values.ImageWidth]("border-image-outset", Initial),
		declare[[2]computed.ImageRepeat]("border-image-repeat", Initial),
	}
}

// BorderTop is Border on the top side alone, which leaves a border's picture.
//
//go:noinline
func BorderTop[W BorderWidthValue, S BorderStyleValue, C ColorValue](width W, kind S, colour C) Group {
	return Group{
		BorderTopWidth(width),
		BorderTopStyle(kind),
		BorderTopColor(colour),
	}
}

// BorderRight is BorderTop on the right.
//
//go:noinline
func BorderRight[W BorderWidthValue, S BorderStyleValue, C ColorValue](width W, kind S, colour C) Group {
	return Group{
		BorderRightWidth(width),
		BorderRightStyle(kind),
		BorderRightColor(colour),
	}
}

// BorderBottom is BorderTop at the bottom.
//
//go:noinline
func BorderBottom[W BorderWidthValue, S BorderStyleValue, C ColorValue](width W, kind S, colour C) Group {
	return Group{
		BorderBottomWidth(width),
		BorderBottomStyle(kind),
		BorderBottomColor(colour),
	}
}

// BorderLeft is BorderTop on the left.
//
//go:noinline
func BorderLeft[W BorderWidthValue, S BorderStyleValue, C ColorValue](width W, kind S, colour C) Group {
	return Group{
		BorderLeftWidth(width),
		BorderLeftStyle(kind),
		BorderLeftColor(colour),
	}
}
