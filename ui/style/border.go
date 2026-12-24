package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// LineWidth is what BorderTopWidth takes: how thick a line is, LineOf a size or
// one of the three widths every page shares.
type LineWidth = values.Width

// The widths a line has by name: 1, 3 and 5 pixels.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	LineThin   = LineWidth{Named: true, Pixels: 1}
	LineMedium = LineWidth{Named: true, Pixels: 3}
	LineThick  = LineWidth{Named: true, Pixels: 5}
)

// LineOf is a line as thick as size, a length of 0 or more.
func LineOf(size Size) LineWidth {
	return LineWidth{Length: size}
}

// LineWidthValue is what a border's width is given: a LineWidth, a keyword of the
// cascade, or a late value.
type LineWidthValue interface {
	LineWidth | Keyword | *Late[LineWidth]
}

// BorderTopWidth is the thickness of an element's top border, which is only drawn
// with a style (BorderTopStyle).
func BorderTopWidth[V LineWidthValue](value V) Declaration {
	return declare[LineWidth]("border-top-width", value)
}

// BorderRightWidth is BorderTopWidth on the right.
func BorderRightWidth[V LineWidthValue](value V) Declaration {
	return declare[LineWidth]("border-right-width", value)
}

// BorderBottomWidth is BorderTopWidth at the bottom.
func BorderBottomWidth[V LineWidthValue](value V) Declaration {
	return declare[LineWidth]("border-bottom-width", value)
}

// BorderLeftWidth is BorderTopWidth on the left.
func BorderLeftWidth[V LineWidthValue](value V) Declaration {
	return declare[LineWidth]("border-left-width", value)
}

// BorderWidth is the same thickness on the four sides.
func BorderWidth[V LineWidthValue](all V) Group {
	return Group{
		BorderTopWidth(all),
		BorderRightWidth(all),
		BorderBottomWidth(all),
		BorderLeftWidth(all),
	}
}

// LineStyle is what BorderTopStyle takes: how a line is drawn.
type LineStyle = values.BorderStyle

// The styles of a line. LineHidden draws nothing, as LineNone, and wins over the
// other borders where those of a table are collapsed.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	LineNone   = LineStyle{Style: computed.BorderNone}
	LineHidden = LineStyle{Style: computed.BorderNone, Hidden: true}
	LineSolid  = LineStyle{Style: computed.BorderSolid}
	LineDashed = LineStyle{Style: computed.BorderDashed}
	LineDotted = LineStyle{Style: computed.BorderDotted}
	LineDouble = LineStyle{Style: computed.BorderDouble}
	LineGroove = LineStyle{Style: computed.BorderGroove}
	LineRidge  = LineStyle{Style: computed.BorderRidge}
	LineInset  = LineStyle{Style: computed.BorderInset}
	LineOutset = LineStyle{Style: computed.BorderOutset}
)

// LineStyleValue is what a border's style is given: a LineStyle, a keyword of the
// cascade, or a late value.
type LineStyleValue interface {
	LineStyle | Keyword | *Late[LineStyle]
}

// BorderTopStyle is how an element's top border is drawn.
func BorderTopStyle[V LineStyleValue](value V) Declaration {
	return declare[LineStyle]("border-top-style", value)
}

// BorderRightStyle is BorderTopStyle on the right.
func BorderRightStyle[V LineStyleValue](value V) Declaration {
	return declare[LineStyle]("border-right-style", value)
}

// BorderBottomStyle is BorderTopStyle at the bottom.
func BorderBottomStyle[V LineStyleValue](value V) Declaration {
	return declare[LineStyle]("border-bottom-style", value)
}

// BorderLeftStyle is BorderTopStyle on the left.
func BorderLeftStyle[V LineStyleValue](value V) Declaration {
	return declare[LineStyle]("border-left-style", value)
}

// BorderStyle is the same style on the four sides.
func BorderStyle[V LineStyleValue](all V) Group {
	return Group{
		BorderTopStyle(all),
		BorderRightStyle(all),
		BorderBottomStyle(all),
		BorderLeftStyle(all),
	}
}

// BorderTopColor is the colour of an element's top border, CurrentColor unless
// given.
func BorderTopColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-top-color", value)
}

// BorderRightColor is BorderTopColor on the right.
func BorderRightColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-right-color", value)
}

// BorderBottomColor is BorderTopColor at the bottom.
func BorderBottomColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-bottom-color", value)
}

// BorderLeftColor is BorderTopColor on the left.
func BorderLeftColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("border-left-color", value)
}

// BorderColor is the same colour on the four sides.
func BorderColor[V ColorValue](all V) Group {
	return Group{
		BorderTopColor(all),
		BorderRightColor(all),
		BorderBottomColor(all),
		BorderLeftColor(all),
	}
}

// TableBorders is what BorderCollapse takes: whether the cells of a table share
// their borders.
type TableBorders = bool

// The borders of a table's cells: each its own, or one between two cells.
const (
	BordersSeparate  TableBorders = false
	BordersCollapsed TableBorders = true
)

// TableBordersValue is what BorderCollapse is given: a TableBorders, a keyword of
// the cascade, or a late value.
type TableBordersValue interface {
	TableBorders | Keyword | *Late[TableBorders]
}

// BorderCollapse is whether the cells of a table share their borders.
func BorderCollapse[V TableBordersValue](value V) Declaration {
	return declare[TableBorders]("border-collapse", value)
}

// CellSpacing is what BorderSpacing takes: the room between the cells of a table,
// SpacingOf the same both ways or SpacingXY.
type CellSpacing = values.BorderSpacing

// SpacingOf is the same room across and down.
func SpacingOf(size Size) CellSpacing {
	return SpacingXY(size, size)
}

// SpacingXY is a room across, between two columns, and one down, between two rows.
func SpacingXY(across, down Size) CellSpacing {
	return CellSpacing{across, down}
}

// CellSpacingValue is what BorderSpacing is given: a CellSpacing, a keyword of the
// cascade, or a late value.
type CellSpacingValue interface {
	CellSpacing | Keyword | *Late[CellSpacing]
}

// BorderSpacing is the room between the cells of a table whose borders are apart.
func BorderSpacing[V CellSpacingValue](value V) Declaration {
	return declare[CellSpacing]("border-spacing", value)
}
