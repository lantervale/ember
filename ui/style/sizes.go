package style

import "github.com/lantervale/ember/internal/values"

// The properties of an element's box that take a Size. One given a Size it has no
// use for, such as PaddingTop(Auto) or a gap below 0, is dropped with a warning by
// the sheet its rule is given to.

// PaddingTop is the room between an element's top border and its content.
//
//go:noinline
func PaddingTop[V SizeValue](value V) Declaration {
	return declare[Size]("padding-top", value)
}

// PaddingRight is PaddingTop on the right.
//
//go:noinline
func PaddingRight[V SizeValue](value V) Declaration {
	return declare[Size]("padding-right", value)
}

// PaddingBottom is PaddingTop at the bottom.
//
//go:noinline
func PaddingBottom[V SizeValue](value V) Declaration {
	return declare[Size]("padding-bottom", value)
}

// PaddingLeft is PaddingTop on the left.
//
//go:noinline
func PaddingLeft[V SizeValue](value V) Declaration {
	return declare[Size]("padding-left", value)
}

// Padding is the same padding on the four sides.
//
//go:noinline
func Padding[V SizeValue](all V) Group {
	return PaddingXY(all, all)
}

// PaddingXY is a padding across, on the left and the right, and one down, at the
// top and the bottom.
//
//go:noinline
func PaddingXY[X, Y SizeValue](across X, down Y) Group {
	return Group{
		PaddingTop(down),
		PaddingRight(across),
		PaddingBottom(down),
		PaddingLeft(across),
	}
}

// MarginTop is the room kept above an element, outside its border. A margin may be
// below 0, which draws the element over what is beside it, and Auto, which takes
// the room left.
//
//go:noinline
func MarginTop[V SizeValue](value V) Declaration {
	return declare[Size]("margin-top", value)
}

// MarginRight is MarginTop on the right.
//
//go:noinline
func MarginRight[V SizeValue](value V) Declaration {
	return declare[Size]("margin-right", value)
}

// MarginBottom is MarginTop below.
//
//go:noinline
func MarginBottom[V SizeValue](value V) Declaration {
	return declare[Size]("margin-bottom", value)
}

// MarginLeft is MarginTop on the left.
//
//go:noinline
func MarginLeft[V SizeValue](value V) Declaration {
	return declare[Size]("margin-left", value)
}

// Margin is the same margin on the four sides.
//
//go:noinline
func Margin[V SizeValue](all V) Group {
	return MarginXY(all, all)
}

// MarginXY is a margin across, on the left and the right, and one down, at the top
// and the bottom.
//
//go:noinline
func MarginXY[X, Y SizeValue](across X, down Y) Group {
	return Group{
		MarginTop(down),
		MarginRight(across),
		MarginBottom(down),
		MarginLeft(across),
	}
}

// Top is how far the top edge of a positioned element is from the top of what
// it is placed in, or how far a relative one is moved down; below 0 it goes beyond.
//
//go:noinline
func Top[V SizeValue](value V) Declaration {
	return declare[Size]("top", value)
}

// Right is Top from the right edge.
//
//go:noinline
func Right[V SizeValue](value V) Declaration {
	return declare[Size]("right", value)
}

// Bottom is Top from the bottom edge.
//
//go:noinline
func Bottom[V SizeValue](value V) Declaration {
	return declare[Size]("bottom", value)
}

// Left is Top from the left edge.
//
//go:noinline
func Left[V SizeValue](value V) Declaration {
	return declare[Size]("left", value)
}

// Inset is the same distance from the four edges.
//
//go:noinline
func Inset[V SizeValue](all V) Group {
	return Group{
		Top(all),
		Right(all),
		Bottom(all),
		Left(all),
	}
}

// RowGap is the room between the rows of a flex container or a grid, Auto what the
// layout gives by itself.
//
//go:noinline
func RowGap[V SizeValue](value V) Declaration {
	return declare[Size]("row-gap", value)
}

// ColumnGap is RowGap between the columns.
//
//go:noinline
func ColumnGap[V SizeValue](value V) Declaration {
	return declare[Size]("column-gap", value)
}

// Gap is the same room between the rows and between the columns.
//
//go:noinline
func Gap[V SizeValue](all V) Group {
	return Group{
		RowGap(all),
		ColumnGap(all),
	}
}

// BorderTopLeftRadius rounds the top left corner of an element.
//
//go:noinline
func BorderTopLeftRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-top-left-radius", radius)
}

// BorderTopRightRadius rounds the top right corner.
//
//go:noinline
func BorderTopRightRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-top-right-radius", radius)
}

// BorderBottomRightRadius rounds the bottom right corner.
//
//go:noinline
func BorderBottomRightRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-bottom-right-radius", radius)
}

// BorderBottomLeftRadius rounds the bottom left corner.
//
//go:noinline
func BorderBottomLeftRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-bottom-left-radius", radius)
}

// BorderRadius rounds the four corners alike.
//
//go:noinline
func BorderRadius[V SizeValue](all V) Group {
	return Group{
		BorderTopLeftRadius(all),
		BorderTopRightRadius(all),
		BorderBottomRightRadius(all),
		BorderBottomLeftRadius(all),
	}
}

// declareCorner gives the property name a round corner of value, a Size or what
// may stand for one.
//
//go:noinline
func declareCorner(name string, value any) Declaration {
	return declareFrom(name, value, values.RoundCorner)
}
