package values

import "github.com/lantervale/ember/ui/internal/computed"

// LayerSize is a layer of background-size or mask-size as declared: cover,
// contain, or a width and a height, auto where it says nothing.
type LayerSize struct {
	Scale         computed.BackgroundScale
	Width, Height Size
}

// AxisPosition is a layer's position along one axis as declared: an offset
// from the axis's start, or from its end.
type AxisPosition struct {
	Offset  Size
	FromEnd bool
}
