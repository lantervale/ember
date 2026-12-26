package values

import "github.com/lantervale/ember/internal/computed"

// AreaAxis is the axis a keyword of a position-area names, of the page or of
// the element's writing mode.
type AreaAxis uint8

const (
	// AreaAnyAxis is center, span-all, and start and end alone: the axis
	// their place in the value gives them.
	AreaAnyAxis AreaAxis = iota
	AreaXAxis
	AreaYAxis
	AreaInlineAxis
	AreaBlockAxis
)

// AreaWord is one keyword of a position-area: the span it gives its axis,
// which axis that is, and whether it counts from the start of that axis in
// the element's writing mode and direction rather than from its left or top.
type AreaWord struct {
	Span    computed.AreaSpan
	Axis    AreaAxis
	Logical bool
	// Self counts from the element's own writing mode, a logical keyword's
	// alone, where the others count from its container's.
	Self bool
}

// PairsWith reports whether w and o make a position-area: one keyword for each
// axis, both of the page, or both of one writing mode. Center and span-all go
// with any.
func (w AreaWord) PairsWith(o AreaWord) bool {
	switch {
	case w.either() || o.either():
		return true
	case w.Axis == AreaXAxis:
		return o.Axis == AreaYAxis
	case w.Axis == AreaYAxis:
		return o.Axis == AreaXAxis
	case w.Self != o.Self:
		return false
	case w.Axis == AreaBlockAxis:
		return o.Axis == AreaInlineAxis
	case w.Axis == AreaInlineAxis:
		return o.Axis == AreaBlockAxis
	}

	return o.Axis == AreaAnyAxis
}

// either reports center and span-all, which are of no axis.
func (w AreaWord) either() bool {
	return w.Axis == AreaAnyAxis && !w.Logical
}

// Area is a position-area as declared: its one or two keywords, none for
// none.
type Area struct {
	Count int
	Words [2]AreaWord
}

// Try is one fallback as declared: a name and flips, or an area.
type Try struct {
	Name  string
	Flips []computed.Flip
	Area  Area
}
