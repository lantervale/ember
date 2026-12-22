package ui

import (
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// boxSides are the margin and padding longhands by name: the side of a
// style.Sides they set, and whether they are margins.
//
//nolint:gochecknoglobals // lookup table
var boxSides = map[string]struct {
	side   int
	margin bool
}{
	"margin-top": {0, true}, "margin-right": {1, true}, "margin-bottom": {2, true}, "margin-left": {3, true},
	"padding-top": {0, false}, "padding-right": {1, false}, "padding-bottom": {2, false}, "padding-left": {3, false},
}

// resolvedBoxSide is a margin or a padding of a box laid out, as Chrome's
// getComputedStyle resolves it: one that is no length alone, a percentage
// or a calculation with one, or an auto margin, in the px layout used.
// False for any other property, for a length, which stays as computed, for
// an inline box, which keeps its computed value, and for an element
// without a box.
func (d *Document) resolvedBoxSide(n *Node, name string) (string, bool) {
	at, ok := boxSides[name]
	if !ok || d.tree == nil {
		return "", false
	}
	b := d.tree.Of[n]
	if b == nil || b.Kind != box.Element {
		return "", false
	}
	if _, shown := d.BoxOf(n); !shown {
		return "", false
	}
	st := dom.Data(n).Style
	if st == nil || st.Display == computed.Inline && len(b.Fragments) > 0 {
		return "", false
	}
	edges, given := b.Padding, st.Padding
	if at.margin {
		edges, given = b.Margin, st.Margin
	}
	l := sidesOf(given)[at.side]
	if l.Kind == computed.Fixed && !l.IsPercent && l.Calc == (computed.Length{}).Calc {
		return "", false
	}
	if l.Kind == computed.Auto && !at.margin {
		return "", false
	}
	used := [4]float32{edges.Top, edges.Right, edges.Bottom, edges.Left}[at.side]

	return pixelsOf(used), true
}
