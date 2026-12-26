package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveShadows is a list of shadows on the element: each length in
// pixels, each colour worked out with the element's colour as
// currentcolor.
func (x *ctx) resolveShadows(list []values.Shadow) []computed.Shadow {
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
// written, offsets then blur then spread, the missing ones 0, the blur never below.
func (x *ctx) resolveShadow(s values.Shadow) computed.Shadow {
	colour := x.resolveColour(s.Colour, x.c.Color)
	var px [4]float32
	for i, l := range s.Lengths {
		if i == len(px) {
			break
		}
		px[i] = x.resolveLength(l).Px
	}

	return computed.Shadow{
		X:            px[0],
		Y:            px[1],
		Blur:         max(px[2], 0),
		Spread:       px[3],
		Color:        colour.c,
		CurrentColor: colour.current,
		Inset:        s.Inset,
	}
}
