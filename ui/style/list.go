package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// ListStyle is what ListStyleType takes: the marker of a list item.
type ListStyle = values.ListStyleType

// The markers of a list item.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	ListNone   = ListStyle{Style: computed.ListNone}
	ListDisc   = ListStyle{Style: computed.ListDisc}
	ListCircle = ListStyle{Style: computed.ListCircle}
	ListSquare = ListStyle{Style: computed.ListSquare}
	// ListDecimal is the item's number: 1, 2, 3.
	ListDecimal = ListCounter("decimal")
	// ListLowerAlpha is a letter: a, b, c.
	ListLowerAlpha = ListCounter("lower-alpha")
	// ListUpperAlpha is ListLowerAlpha in capitals.
	ListUpperAlpha = ListCounter("upper-alpha")
	// ListLowerRoman is a Roman number: i, ii, iii.
	ListLowerRoman = ListCounter("lower-roman")
	// ListUpperRoman is ListLowerRoman in capitals.
	ListUpperRoman = ListCounter("upper-roman")
)

// ListCounter is the item's number in the counter style of that name.
//
//go:noinline
func ListCounter(name string) ListStyle {
	return ListStyle{
		Style: computed.ListCounter,
		Name:  name,
	}
}

// ListStyleTypeValue is what ListStyleType is given: a ListStyle, a keyword of the
// cascade, or a late value.
type ListStyleTypeValue interface {
	ListStyle | Keyword | *Late[ListStyle]
}

// ListStyleType is the marker of a list item, which a list hands its items.
//
//go:noinline
func ListStyleType[V ListStyleTypeValue](value V) Declaration {
	return declare[ListStyle]("list-style-type", value)
}

// ListStylePositionKind is what ListStylePosition takes: where the marker of a list
// item stands. It is made by name: ListOutside, ListInside.
type ListStylePositionKind struct {
	inside bool
}

// The places of a marker: beside the item, or at the start of its first line.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	ListOutside = ListStylePositionKind{}
	ListInside  = ListStylePositionKind{inside: true}
)

// ListStylePositionValue is what ListStylePosition is given: a ListStylePositionKind,
// a keyword of the cascade, or a late value.
type ListStylePositionValue interface {
	ListStylePositionKind | Keyword | *Late[ListStylePositionKind]
}

// ListStylePosition is where the marker of a list item stands, which a list hands its
// items.
//
//go:noinline
func ListStylePosition[V ListStylePositionValue](value V) Declaration {
	return declareFrom("list-style-position", value, markerInside)
}

func markerInside(kind ListStylePositionKind) bool {
	return kind.inside
}
