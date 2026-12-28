package ui

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

const (
	propTransformOrigin   = "transform-origin"
	propPerspectiveOrigin = "perspective-origin"
)

// resolvedOrigin is a laid out element's transform-origin or
// perspective-origin in pixels of its border box, as Chrome's
// getComputedStyle resolves them; false for any other name and an
// element without a box.
func (d *Document) resolvedOrigin(n *Node, name string) (string, bool) {
	if name != propTransformOrigin && name != propPerspectiveOrigin {
		return "", false
	}
	if d.tree == nil || d.tree.Of[n] == nil {
		return "", false
	}
	if _, shown := d.BoxOf(n); !shown {
		return "", false
	}
	st := dom.Data(n).Shown
	if st == nil {
		st = dom.Data(n).Style
	}
	if st == nil {
		return "", false
	}

	origin := st.PerspectiveOrigin
	if name == propTransformOrigin {
		origin = st.TransformOrigin
	}
	border := dom.BorderBoxOf(n)
	x := pixelsOf(resolvedLength(origin.Width, border.W))
	y := pixelsOf(resolvedLength(origin.Height, border.H))
	text := x + " " + y
	if name == propTransformOrigin && st.TransformOriginZ != 0 {
		text += " " + pixelsOf(st.TransformOriginZ)
	}
	return text, true
}

func resolvedLength(l computed.Length, ref float32) float32 {
	v, _ := l.Resolve(ref)
	return v
}
