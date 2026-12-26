package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// FloatSide is what Float takes: the side an element leaves the lines for.
type FloatSide = values.FloatSide

// The sides of a float. FloatStart and FloatEnd follow the direction of the text.
const (
	FloatNone  FloatSide = "none"
	FloatLeft  FloatSide = "left"
	FloatRight FloatSide = "right"
	FloatStart FloatSide = "inline-start"
	FloatEnd   FloatSide = "inline-end"
)

// FloatValue is what Float is given: a FloatSide, a keyword of the cascade, or a
// late value.
type FloatValue interface {
	FloatSide | Keyword | *Late[FloatSide]
}

// Float takes an element out of the lines to a side, the text beside it.
//
//go:noinline
func Float[V FloatValue](value V) Declaration {
	return declare[FloatSide]("float", value)
}

// ClearSide is what Clear takes: the floats an element goes below.
type ClearSide = values.ClearSide

// The floats to go below. ClearStart and ClearEnd follow the direction of the text.
const (
	ClearNone  ClearSide = "none"
	ClearLeft  ClearSide = "left"
	ClearRight ClearSide = "right"
	ClearBoth  ClearSide = "both"
	ClearStart ClearSide = "inline-start"
	ClearEnd   ClearSide = "inline-end"
)

// ClearValue is what Clear is given: a ClearSide, a keyword of the cascade, or a
// late value.
type ClearValue interface {
	ClearSide | Keyword | *Late[ClearSide]
}

// Clear puts an element below the floats before it.
//
//go:noinline
func Clear[V ClearValue](value V) Declaration {
	return declare[ClearSide]("clear", value)
}

// VerticalPlace is what VerticalAlign takes: where a box stands on its line, or a
// cell's content in the cell.
type VerticalPlace = values.Vertical

// The places on a line.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	VerticalBaseline   = values.Vertical{Align: computed.AlignBaselineText}
	VerticalSub        = values.Vertical{Align: computed.AlignSub}
	VerticalSuper      = values.Vertical{Align: computed.AlignSuper}
	VerticalTextTop    = values.Vertical{Align: computed.AlignTextTop}
	VerticalTextBottom = values.Vertical{Align: computed.AlignTextBottom}
	VerticalMiddle     = values.Vertical{Align: computed.AlignMiddle}
	VerticalTop        = values.Vertical{Align: computed.AlignTop}
	VerticalBottom     = values.Vertical{Align: computed.AlignBottom}
)

// RaisedBy is the place shift above the baseline, a percentage one of the height of
// the line.
//
//go:noinline
func RaisedBy(shift Size) VerticalPlace {
	return VerticalPlace{
		Align: computed.AlignLength,
		Shift: shift,
	}
}

// VerticalValue is what VerticalAlign is given: a VerticalPlace, a keyword of the
// cascade, or a late value.
type VerticalValue interface {
	VerticalPlace | Keyword | *Late[VerticalPlace]
}

// VerticalAlign is where a box stands on its line, or a cell's content in the cell.
//
//go:noinline
func VerticalAlign[V VerticalValue](value V) Declaration {
	return declare[VerticalPlace]("vertical-align", value)
}
