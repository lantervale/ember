package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// livelyHalf is a column holding what the passes after layout gather: a scroller, a
// sticky box, a badge placed from above, a box that remembers its size, and a label.
func livelyHalf() (*dom.Node, map[string]*dom.Node) {
	parts := map[string]*dom.Node{}
	parts["scroller"] = blockOf(40, func(st *computed.Computed) {
		st.Overflow.Height = computed.Scroll
		st.Overflow.Width = computed.Hidden
	}, blockOf(200, nil))
	parts["sticky"] = blockOf(20, func(st *computed.Computed) {
		st.Position = computed.Sticky
		st.Inset.Top = computed.Px(0)
	})
	parts["badge"] = el(dom.Div, absolute)
	parts["row"] = blockOf(20, nil, parts["badge"])
	parts["cb"] = blockOf(60, func(st *computed.Computed) { st.Position = computed.Relative }, parts["row"])
	parts["remembers"] = blockOf(30, func(st *computed.Computed) { st.ContainIntrinsic.Height.Auto = true })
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

	restyle(rightParts["label"], func(st *computed.Computed) { st.Size.Height = computed.Px(50) })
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

	restyle(first, func(st *computed.Computed) { st.Size.Height = computed.Px(20.4) })
	kept := layKept(&r, root, 400)
	fresh := lay(root, 400)

	assert.Equal(t, boxes(fresh), boxes(kept))
	assert.False(t, r.nodes[second].still, "it stands lower, and its rounding depends on where")
	assert.False(t, r.nodes[inner].still)
}

// A box whose lines run across its parent's is written again when its parent is laid out
// anew, though nothing changed in it: at a new width, as a window resized gives.
func TestAStillBoxOfAnotherWritingModeKeepsItsSizeAsItsParentIsLaidOutAgain(t *testing.T) {
	for name, mode := range map[string]computed.WritingMode{
		"horizontal-tb": computed.HorizontalTB,
		"vertical-rl":   computed.VerticalRL,
		"vertical-lr":   computed.VerticalLR,
		"sideways-rl":   computed.SidewaysRL,
		"sideways-lr":   computed.SidewaysLR,
	} {
		t.Run(name, func(t *testing.T) {
			sideways := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.Block
				st.Mode = mode
				st.Size.Width, st.Size.Height = computed.Px(120), computed.Px(80)
				st.Overflow.Width, st.Overflow.Height = computed.Scroll, computed.Scroll
				st.Padding.Left, st.Padding.Top = computed.Px(7), computed.Px(3)
				st.Margin.Left = computed.Px(11)
			}, blockOf(300, nil), el(dom.P, block, text("HH HH")))
			root := el(dom.Div, block, blockOf(20, nil), sideways)
			var r Retained

			layKept(&r, root, 400)
			for i, width := range []float32{360, 320, 280} {
				kept := layKept(&r, root, width)
				fresh := lay(root, width)

				require.True(t, r.nodes[sideways].still, "nothing changed in it")
				assert.Equal(t, boxes(fresh), boxes(kept), "layout %d", i+2)
			}
		})
	}
}
