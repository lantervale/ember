package css

import (
	"errors"
	"fmt"
	"slices"

	"github.com/lantervale/ember/ui/internal/computed"
)

// checkClip takes auto or rect() of four edges, each a length or auto,
// all split by commas or all by whitespace, as Chrome takes them
// (decision 0246).
func checkClip(v []Component) error {
	_, err := readClipRect(v)
	return err
}

// readClipRectValue reads a clip value as its described entry does.
func readClipRectValue(v []Component) (specifiedClipRect, bool) {
	r, err := readClipRect(v)

	return r, err == nil
}

// rectEdges are rect()'s four arguments, split by commas or, where it
// has none, by whitespace; a mix of the two is an error.
func rectEdges(args []Component) ([]Component, error) {
	isComma := func(c Component) bool { return c.Kind == Comma }
	var edges []Component
	if slices.ContainsFunc(args, isComma) {
		for _, part := range splitOn(args, isComma) {
			part = items(part)
			if len(part) != 1 {
				return nil, errors.New("expected four values all split by commas or all by spaces")
			}
			edges = append(edges, part[0])
		}
	} else {
		edges = items(args)
	}
	if len(edges) != 4 {
		return nil, fmt.Errorf("expected 4 values, found %d", len(edges))
	}
	return edges, nil
}

// clipRects interpolates two rect()s edge by edge where both have their
// auto edges on the same sides, as Chrome does; any other two flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var clipRects = interp[computed.ClipRect]{
	lerp: func(a, b computed.ClipRect, t float32) (computed.ClipRect, bool) {
		if !a.Set || !b.Set || a.Auto != b.Auto {
			return a, false
		}
		out := b
		out.Edges = computed.Sides[float32]{
			Top: lerpf(a.Edges.Top, b.Edges.Top, t), Right: lerpf(a.Edges.Right, b.Edges.Right, t),
			Bottom: lerpf(a.Edges.Bottom, b.Edges.Bottom, t), Left: lerpf(a.Edges.Left, b.Edges.Left, t),
		}
		return out, true
	},
	equal: same[computed.ClipRect],
}
