package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// resolveShadows is a list of shadows on the element: each length in
// pixels, each colour worked out with the element's colour as
// currentcolor.
func (x *ctx) resolveShadows(list []specifiedShadow) []computed.Shadow {
	if list == nil {
		return nil
	}

	out := make([]computed.Shadow, len(list))
	for i, s := range list {
		out[i] = x.resolveShadow(s)
	}

	return out
}

// resolveShadow is one shadow on the element: its lengths in the order
// written, offsets then blur then spread, the missing ones 0.
func (x *ctx) resolveShadow(s specifiedShadow) computed.Shadow {
	var px [4]float32
	for i, l := range s.lengths {
		if i == len(px) {
			break
		}
		px[i] = x.resolveLength(l).Px
	}

	return computed.Shadow{
		X:            px[0],
		Y:            px[1],
		Blur:         px[2],
		Spread:       px[3],
		Color:        x.resolveShadowColour(s.colour),
		CurrentColor: s.colour.kind == colourCurrent,
		Inset:        s.inset,
	}
}

// resolveShadowColour is a shadow's colour on the element, as a colour
// longhand's is: currentcolor the element's colour, in a colour function
// too, a system colour and light-dark() in the element's scheme.
func (x *ctx) resolveShadowColour(s specifiedColour) color.Color {
	return x.resolveColour(s, x.c.Color).c
}
