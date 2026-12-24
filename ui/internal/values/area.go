package values

import "github.com/lantervale/ember/ui/internal/computed"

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
