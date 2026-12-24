package values

import "github.com/lantervale/ember/internal/computed"

// The values of the longhands that name things or choose among a few words,
// as the computed style keeps them: the language reads each, the engine
// stores it in the fields of the computed style. Each is its own computed
// value too: none needs the element.

// SnapType is scroll-snap-type: the axes a scroller snaps on, none for none,
// and whether it must (mandatory) rather than may (proximity).
type SnapType struct {
	Axes      computed.SnapAxes
	Mandatory bool
}

// ComputedSnapAlign is scroll-snap-align: the block alignment, Y, and the
// inline one, X.
type ComputedSnapAlign struct {
	Y, X computed.SnapAlign
}

// ScrollbarWidth is scrollbar-width in two flags: none, no gutter and no
// bars, and thin. The zero value is auto.
type ScrollbarWidth struct {
	None bool
	Thin bool
}

// Gutter is scrollbar-gutter in two flags: stable, the vertical bar's room
// kept whether it shows, and both-edges beside it. The zero value is auto.
type Gutter struct {
	Stable    bool
	BothEdges bool
}

// Quotes is quotes: the marks, and none.
type Quotes struct {
	Marks []string
	None  bool
}

// HyphenChar is hyphenate-character: the string when chosen.
type HyphenChar struct {
	Chosen bool
	Char   string
}

// ComputedAnchorScope is anchor-scope: none, all, or the names.
type ComputedAnchorScope struct {
	Scope computed.AnchorScope
	Names []string
}

// ComputedPositionAnchor is position-anchor: normal, none, auto, or the name.
type ComputedPositionAnchor struct {
	Anchor computed.PositionAnchor
	Name   string
}

// Smoothing is -webkit-font-smoothing: at most one of the three ways to draw
// the text's edges, none for auto.
type Smoothing struct {
	Pixel, Exact, Subpixel bool
}

// LineClamp is line-clamp: the lines it keeps, or auto, and the words beside
// them.
type LineClamp struct {
	Lines      int
	NoEllipsis bool
	Auto       bool
	Legacy     bool
}
