package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestMarginsCollapsingThroughEveryChildLeaveTheTopOnce(t *testing.T) {
	empty := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Margin = computed.Sides[computed.Length]{Top: computed.Px(16), Bottom: computed.Px(16)}
	})
	framed := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Border.Bottom = 10
	}, empty)
	root := el(dom.Div, func(st *computed.Computed) { st.Display, st.FlowRoot = computed.Block, true }, framed)
	tr := lay(root, 200)
	assert.Equal(t, float32(16), tr.Of[framed].Rect().Y, "the empty block's margins out of its top")
	assert.Equal(t, float32(10), tr.Of[framed].Rect().H, "its border alone below them, as Chrome")
	assert.Equal(t, float32(26), tr.Of[root].Rect().H)
}

func TestTheRootsAutoMarginsShareTheViewportsWidth(t *testing.T) {
	root := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Px(100)
		st.Margin.Left, st.Margin.Right = computed.Length{Kind: computed.Auto}, computed.Length{Kind: computed.Auto}
	})
	tr := lay(root, 300)
	assert.Equal(t, float32(100), tr.Of[root].Rect().X, "centred, as Chrome centres html")
}

func TestAMaxHeightThatCutsTheContentKeepsItsLastMarginIn(t *testing.T) {
	last := func(h float32) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display, st.Size.Height, st.Margin.Bottom = computed.Block, computed.Px(h), computed.Px(10)
		})
	}
	held := func(st *computed.Computed) { st.Display, st.MaxSize.Height = computed.Block, computed.Px(20) }
	cut, fits := el(dom.Div, held, last(30)), el(dom.Div, held, last(15))
	after, next := el(dom.Div, block), el(dom.Div, block)
	root := func(st *computed.Computed) { st.Display, st.FlowRoot = computed.Block, true }
	tr := lay(el(dom.Div, root, cut, after, fits, next), 200)
	assert.Equal(t, float32(20), tr.Of[after].Rect().Y, "the cut content's margin stays inside, as Chrome's")
	assert.Equal(t, float32(20+15+10), tr.Of[next].Rect().Y, "content the max-height doesn't cut lets it out")
}
