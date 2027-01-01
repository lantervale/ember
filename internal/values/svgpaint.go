package values

import "github.com/lantervale/ember/internal/computed"

// SvgPaint is fill or stroke as declared: the address of a gradient or a pattern, "" for none, then
// what stands in for it, or the paint itself: none, or a colour.
type SvgPaint struct {
	Server string
	Kind   computed.SvgPaintKind
	Colour ColourValue
}
