package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// livelyHalf is a column holding what the passes after layout gather: a scroller, a
// sticky box, a badge placed from above, a box that remembers its size, and a label.
func livelyHalf() (*dom.Node, map[string]*dom.Node) {
	parts := map[string]*dom.Node{}
	parts["scroller"] = blockOf(40, func(st *style.Computed) {
		st.Overflow.Height = style.Scroll
		st.Overflow.Width = style.Hidden
	}, blockOf(200, nil))
	parts["sticky"] = blockOf(20, func(st *style.Computed) {
		st.Position = style.Sticky
		st.Inset.Top = style.Px(0)
	})
	parts["badge"] = el(dom.Div, absolute)
	parts["row"] = blockOf(20, nil, parts["badge"])
	parts["cb"] = blockOf(60, func(st *style.Computed) { st.Position = style.Relative }, parts["row"])
	parts["remembers"] = blockOf(30, func(st *style.Computed) { st.ContainIntrinsic.Height.Auto = true })
	parts["label"] = el(dom.P, block, text("HH HH"))
	half := el(dom.Div, block,
		parts["scroller"],
		parts["sticky"],
		parts["cb"],
		parts["remembers"],
		parts["label"])

	return half, parts
}

// gathered is what the passes after layout gather of tr, by node: the live boxes with
// their offsets, the remembering boxes and the boxes marked as escaping.
func gathered(tr *box.Tree) map[*dom.Node]string {
	out := map[*dom.Node]string{}
	for i, b := range tr.Live {
		out[b.Node] += fmt.Sprintf("live %v %v;", tr.Applied[i][0], tr.Applied[i][1])
	}
	for _, b := range tr.Remembering {
		out[b.Node] += "remembers;"
	}
	for n, b := range tr.Of {
		if b.Escapes {
			out[n] += "escapes;"
		}
	}

	return out
}

func TestAKeptLayoutLeavesAStillSubtreeAsItIsAndGathersTheSame(t *testing.T) {
	left, leftParts := livelyHalf()
	right, rightParts := livelyHalf()
	root := el(dom.Div, block, left, right)
	var r Retained
	layKept(&r, root, 400)
	leftBoxes := map[string]*box.Box{}
	for name, e := range leftParts {
		leftBoxes[name] = r.of[e]
	}

	restyle(rightParts["label"], func(st *style.Computed) { st.Size.Height = style.Px(50) })
	kept := layKept(&r, root, 400)
	fresh := lay(root, 400)

	require.Equal(t, boxes(fresh), boxes(kept), "the kept layout is the fresh one")
	assert.True(t, r.nodes[left].still, "nothing changed under the left half, which stands where it was")
	assert.False(t, r.nodes[right].still)
	assert.False(t, r.nodes[root].still)
	for name, e := range leftParts {
		assert.Same(t, leftBoxes[name], kept.Of[e], name)
	}
	keptGathered, freshGathered := gathered(kept), gathered(fresh)
	assert.Equal(t, len(freshGathered), len(keptGathered))
	for e, want := range freshGathered {
		assert.Equal(t, want, keptGathered[e])
	}
	assert.Contains(t, keptGathered[leftParts["scroller"]], "live")
	assert.Contains(t, keptGathered[leftParts["sticky"]], "live")
	assert.Contains(t, keptGathered[leftParts["remembers"]], "remembers")
	assert.Contains(t, keptGathered[leftParts["row"]], "escapes")
}

func TestAStillSubtreeMovedWholeIsRoundedAgain(t *testing.T) {
	first := blockOf(20, nil)
	inner := blockOf(20, nil, el(dom.P, block, text("HH")))
	second := blockOf(40, nil, inner)
	root := el(dom.Div, block, first, second)
	var r Retained
	layKept(&r, root, 400)

	restyle(first, func(st *style.Computed) { st.Size.Height = style.Px(20.4) })
	kept := layKept(&r, root, 400)
	fresh := lay(root, 400)

	assert.Equal(t, boxes(fresh), boxes(kept))
	assert.False(t, r.nodes[second].still, "it stands lower, and its rounding depends on where")
	assert.False(t, r.nodes[inner].still)
}
