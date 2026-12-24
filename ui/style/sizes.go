package style

import "github.com/lantervale/ember/internal/values"

// The properties of an element's box that take a Size. One given a Size it has no
// use for, such as PaddingTop(Auto) or a gap below 0, is dropped with a warning by
// the sheet its rule is given to.

// PaddingTop is the room between an element's top border and its content.
func PaddingTop[V SizeValue](value V) Declaration {
	return declare[Size]("padding-top", value)
}

// PaddingRight is PaddingTop on the right.
func PaddingRight[V SizeValue](value V) Declaration {
	return declare[Size]("padding-right", value)
}

// PaddingBottom is PaddingTop at the bottom.
func PaddingBottom[V SizeValue](value V) Declaration {
	return declare[Size]("padding-bottom", value)
}

// PaddingLeft is PaddingTop on the left.
func PaddingLeft[V SizeValue](value V) Declaration {
	return declare[Size]("padding-left", value)
}

// Padding is the same padding on the four sides.
func Padding[V SizeValue](all V) Group {
	return PaddingXY(all, all)
}

// PaddingXY is a padding across, on the left and the right, and one down, at the
// top and the bottom.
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
func MarginTop[V SizeValue](value V) Declaration {
	return declare[Size]("margin-top", value)
}

// MarginRight is MarginTop on the right.
func MarginRight[V SizeValue](value V) Declaration {
	return declare[Size]("margin-right", value)
}

// MarginBottom is MarginTop below.
func MarginBottom[V SizeValue](value V) Declaration {
	return declare[Size]("margin-bottom", value)
}

// MarginLeft is MarginTop on the left.
func MarginLeft[V SizeValue](value V) Declaration {
	return declare[Size]("margin-left", value)
}

// Margin is the same margin on the four sides.
func Margin[V SizeValue](all V) Group {
	return MarginXY(all, all)
}

// MarginXY is a margin across, on the left and the right, and one down, at the top
// and the bottom.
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
func Top[V SizeValue](value V) Declaration {
	return declare[Size]("top", value)
}

// Right is Top from the right edge.
func Right[V SizeValue](value V) Declaration {
	return declare[Size]("right", value)
}

// Bottom is Top from the bottom edge.
func Bottom[V SizeValue](value V) Declaration {
	return declare[Size]("bottom", value)
}

// Left is Top from the left edge.
func Left[V SizeValue](value V) Declaration {
	return declare[Size]("left", value)
}

// Inset is the same distance from the four edges.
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
func RowGap[V SizeValue](value V) Declaration {
	return declare[Size]("row-gap", value)
}

// ColumnGap is RowGap between the columns.
func ColumnGap[V SizeValue](value V) Declaration {
	return declare[Size]("column-gap", value)
}

// Gap is the same room between the rows and between the columns.
func Gap[V SizeValue](all V) Group {
	return Group{
		RowGap(all),
		ColumnGap(all),
	}
}

// BorderTopLeftRadius rounds the top left corner of an element.
func BorderTopLeftRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-top-left-radius", radius)
}

// BorderTopRightRadius rounds the top right corner.
func BorderTopRightRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-top-right-radius", radius)
}

// BorderBottomRightRadius rounds the bottom right corner.
func BorderBottomRightRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-bottom-right-radius", radius)
}

// BorderBottomLeftRadius rounds the bottom left corner.
func BorderBottomLeftRadius[V SizeValue](radius V) Declaration {
	return declareCorner("border-bottom-left-radius", radius)
}

// BorderRadius rounds the four corners alike.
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
func declareCorner(name string, value any) Declaration {
	return declareFrom(name, value, values.RoundCorner)
}
