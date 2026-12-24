package values

import "github.com/lantervale/ember/ui/internal/computed"

// ContainerType is container-type as declared: its kind, and whether
// scroll-state is in it.
type ContainerType struct {
	Kind        computed.ContainerType
	ScrollState bool
}

// IntrinsicSize is one axis of contain-intrinsic-size as declared: auto or
// not, then none or a length.
type IntrinsicSize struct {
	Auto   bool
	None   bool
	Length Size
}

// Clipping is overflow-clip-margin as declared: a visual box, a length, or
// both.
type Clipping struct {
	Box    computed.ClipBox
	Length Size
	Sized  bool
}

// ScrollbarColour is scrollbar-color as declared: auto, or the thumb's
// colour then the track's.
type ScrollbarColour struct {
	Coloured     bool
	Thumb, Track ColourValue
}

// Origin is transform-origin as declared: its x and y, an edge word as its
// percentage, and its z when given.
type Origin struct {
	X, Y  Size
	Z     Size
	Depth bool
}

// Visibility is visibility as declared: visible, hidden, or collapse.
type Visibility struct {
	Visible, Collapse bool
}

// ZIndex is z-index as declared: auto, or a whole number.
type ZIndex struct {
	Auto bool
	N    Whole
}

// BorderSpacing is border-spacing as declared: one length for both axes,
// or the horizontal then the vertical.
type BorderSpacing [2]Size
