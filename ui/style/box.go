package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// BoxSizingKind is what BoxSizing takes: which box Width and Height size.
type BoxSizingKind = computed.BoxSizing

// The boxes a size may be of: the one the border closes, padding included, or the
// content's alone.
const (
	BorderBox  = computed.BorderBox
	ContentBox = computed.ContentBox
)

// BoxSizingValue is what BoxSizing is given: a BoxSizingKind, a keyword of the
// cascade, or a late value.
type BoxSizingValue interface {
	BoxSizingKind | Keyword | *Late[BoxSizingKind]
}

// BoxSizing is which box of an element its Width and Height size.
//
//go:noinline
func BoxSizing[V BoxSizingValue](value V) Declaration {
	return declare[BoxSizingKind]("box-sizing", value)
}

// OverflowKind is what Overflow takes: what becomes of the content an element has
// no room for.
type OverflowKind = computed.Overflow

// The ways out of room.
const (
	// OverflowVisible draws it outside the box.
	OverflowVisible = computed.Visible
	// OverflowHidden cuts it; a program may still scroll to it.
	OverflowHidden = computed.Hidden
	// OverflowClip cuts it, and nothing scrolls.
	OverflowClip = computed.Clip
	// OverflowScroll scrolls, its bars always there.
	OverflowScroll = computed.Scroll
	// OverflowAuto scrolls where there is more than fits.
	OverflowAuto = computed.OverflowAuto
)

// OverflowValue is what Overflow is given: an OverflowKind, a keyword of the
// cascade, or a late value.
type OverflowValue interface {
	OverflowKind | Keyword | *Late[OverflowKind]
}

// OverflowX is what becomes of the content too wide for an element.
//
//go:noinline
func OverflowX[V OverflowValue](value V) Declaration {
	return declare[OverflowKind]("overflow-x", value)
}

// OverflowY is OverflowX down the page.
//
//go:noinline
func OverflowY[V OverflowValue](value V) Declaration {
	return declare[OverflowKind]("overflow-y", value)
}

// Overflow is OverflowX and OverflowY in one call.
//
//go:noinline
func Overflow[V OverflowValue](both V) Group {
	return Group{
		OverflowX(both),
		OverflowY(both),
	}
}

// ScrollbarKind is what ScrollbarWidth takes: how wide a scroller's bars are.
type ScrollbarKind = values.ScrollbarWidth

// The widths of scrollbars.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	ScrollbarAuto = ScrollbarKind{}
	ScrollbarThin = ScrollbarKind{Thin: true}
	// ScrollbarNone draws no bar and keeps no room for one: the content still scrolls.
	ScrollbarNone = ScrollbarKind{None: true}
)

// ScrollbarValue is what ScrollbarWidth is given: a ScrollbarKind, a keyword of the
// cascade, or a late value.
type ScrollbarValue interface {
	ScrollbarKind | Keyword | *Late[ScrollbarKind]
}

// ScrollbarWidth is how wide an element's scrollbars are, both of them.
//
//go:noinline
func ScrollbarWidth[V ScrollbarValue](value V) Declaration {
	return declare[ScrollbarKind]("scrollbar-width", value)
}

// VisibilityKind is what Visibility takes: whether an element is drawn.
type VisibilityKind = values.Visibility

// The kinds of visibility.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	VisibilityVisible = VisibilityKind{Visible: true}
	// VisibilityHidden draws nothing and keeps the room.
	VisibilityHidden = VisibilityKind{}
	// VisibilityCollapse is VisibilityHidden, and gives back the room of a table's
	// row or column.
	VisibilityCollapse = VisibilityKind{Collapse: true}
)

// VisibilityValue is what Visibility is given: a VisibilityKind, a keyword of the
// cascade, or a late value.
type VisibilityValue interface {
	VisibilityKind | Keyword | *Late[VisibilityKind]
}

// Visibility is whether an element is drawn, which what it holds inherits.
//
//go:noinline
func Visibility[V VisibilityValue](value V) Declaration {
	return declare[VisibilityKind]("visibility", value)
}

// ZIndexPlace is what a late ZIndex settles to: ZIndexAuto or a whole number.
type ZIndexPlace = values.ZIndex

// ZIndexAuto leaves an element at its place in the document, with no stack of its
// own.
//
//nolint:gochecknoglobals // a constant of a struct type
var ZIndexAuto = ZIndexPlace{Auto: true}

// ZIndexValue is what ZIndex is given: a whole number, ZIndexAuto, a keyword of the
// cascade, or a late value.
type ZIndexValue interface {
	int | ZIndexPlace | Keyword | *Late[ZIndexPlace]
}

// ZIndex is where a positioned element is drawn among the others of its stack, the
// highest on top.
//
//go:noinline
func ZIndex[V ZIndexValue](value V) Declaration {
	const name = "z-index"

	number, isNumber := any(value).(int)
	if !isNumber {
		return declare[ZIndexPlace](name, value)
	}

	return declare[ZIndexPlace](name, ZIndexPlace{N: wholeNumber(number)})
}

func wholeNumber(number int) values.Whole {
	return values.Whole{
		Plain: true,
		Num:   float64(number),
	}
}

// Opacity is how opaque an element and all it holds are, from 0, not seen, to 1.
//
//go:noinline
func Opacity[V NumberValue](value V) Declaration {
	return declareNumber("opacity", value)
}

// PointerEventsKind is what PointerEvents takes: whether the pointer finds an
// element. It is made by name: PointerEventsAuto, PointerEventsNone.
type PointerEventsKind struct {
	none bool
}

// The ways the pointer finds an element: as its box is, or never, its clicks and
// its hover going to what is under it.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	PointerEventsAuto = PointerEventsKind{}
	PointerEventsNone = PointerEventsKind{none: true}
)

// PointerEventsValue is what PointerEvents is given: a PointerEventsKind, a keyword
// of the cascade, or a late value.
type PointerEventsValue interface {
	PointerEventsKind | Keyword | *Late[PointerEventsKind]
}

// PointerEvents is whether the pointer finds an element, which what it holds
// inherits: a child given PointerEventsAuto is found inside a parent the pointer
// passes through.
//
//go:noinline
func PointerEvents[V PointerEventsValue](value V) Declaration {
	return declareFrom("pointer-events", value, pointerNone)
}

// pointerNone is the engine's value of kind: whether the pointer passes through.
func pointerNone(kind PointerEventsKind) bool {
	return kind.none
}
