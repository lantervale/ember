package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// longPage is n paragraphs of prose in a block, each wrapping over a few lines at
// 300 points.
func longPage(n int) (*dom.Node, []*dom.Node) {
	var paras []*dom.Node
	page := el(dom.Div, block)
	for i := range n {
		words := fmt.Sprintf("paragraph %d of the page, with enough words to wrap over a few lines", i)
		p := el(dom.P, block, text(words))
		paras = append(paras, p)
		page.Append(p)
	}

	return page, paras
}

func TestAOneParagraphChangeOnALongPagePlacesThatParagraphAndMovesTheRest(t *testing.T) {
	const n = 2000
	page, paras := longPage(n)
	var r Retained
	layKept(&r, page, 300)

	rewritten := "a paragraph rewritten, long enough to wrap over more lines than before, and then some"
	paras[1000].Children()[0].SetText(rewritten)
	lookups := 0
	tr := Layout(page, geom.V2(300, 600), ahemFonts{}, Retain(&r), countLookups(&lookups))

	assert.Less(t, lookups, n/20, "a one-paragraph edit lays that paragraph out, not every one")
	assert.Equal(t, boxes(lay(page, 300)), boxes(tr), "as a fresh layout")
}

func BenchmarkAOneParagraphChangeOnALongPage(b *testing.B) {
	page, paras := longPage(2000)
	var r Retained
	layKept(&r, page, 300)
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		i++
		paras[1000].Children()[0].SetText(fmt.Sprintf("rewritten %d times, a paragraph with words to wrap over lines", i))
		layKept(&r, page, 300)
	}
}

func TestABlockPlacedBesideAFloatForgetsItsSteps(t *testing.T) {
	f := el(dom.Div, float(computed.FloatNone, 60, 40))
	p := el(dom.P, block, text("one two three four five six seven eight nine ten eleven"))
	q := el(dom.P, block, text("one two three four five six seven eight nine ten eleven"))
	root := el(dom.Div, block, f, el(dom.Div, block, p, q))
	var r Retained
	for i, side := range []computed.Float{computed.FloatNone, computed.FloatLeft, computed.FloatNone} {
		restyle(f, func(st *computed.Computed) { st.Float = side })
		kept := boxes(layKept(&r, root, 200))
		assert.Equal(t, boxes(lay(root, 200)), kept, "step %d", i)
	}
}

// A block below a float that ended above it keeps its steps: the float cannot reach its
// children, so their steps replay, where a page with one float anywhere lost them all.
// A float still reaching below the block's top, or one of its own, holds them back.
func TestABlockBelowAFloatThatEndedKeepsItsSteps(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 60, 40))
	spacer := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Px(100)
	}
	p := el(dom.P, block, text("one two three four five six seven eight nine ten eleven"))
	q := el(dom.P, block, text("one two three four five six seven eight nine ten eleven"))
	below := el(dom.Div, block, p, q)
	root := el(dom.Div, block, f, el(dom.Div, spacer), below)
	var r Retained
	kept := layKept(&r, root, 200)
	require.Equal(t, boxes(lay(root, 200)), boxes(kept))

	q.Children()[0].SetText("twelve thirteen fourteen fifteen sixteen seventeen eighteen")
	kept = layKept(&r, root, 200)

	assert.Equal(t, boxes(lay(root, 200)), boxes(kept), "as a fresh layout")
	assert.NotNil(t, r.nodes[below].steps, "the block below the float keeps its steps")
}

// A child moved down by a relative offset, whose text reaches a float above its parent,
// is replayed from its step while a sibling changes; the parent's reach must count how
// far the replayed child reached, or its own cache is keyed on too short a view of the
// floats, and the float growing wider above goes unseen. engine-core's case on #1486.
func TestAReplayedChildTellsItsParentHowFarItReached(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 60, 30))
	before := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Px(40)
	})
	high := el(dom.P, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Margin.Top = computed.Px(-30)
	}, text("one two three four five six seven eight nine ten eleven"))
	moved := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Relative
		st.Inset.Top = computed.Px(60)
		st.Padding.Top = computed.Px(1)
	}, high)
	words := text("last words")
	parent := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Padding.Top = computed.Px(1)
	}, moved, el(dom.P, block, words))
	root := el(dom.Div, block, f, before, parent)

	var r Retained
	layKept(&r, root, 200)
	words.SetText("other words at the end")
	kept := drawn(layKept(&r, root, 200))
	require.Equal(t, drawn(lay(root, 200)), kept, "the sibling changed")

	restyle(f, float(computed.FloatLeft, 120, 30))
	kept = drawn(layKept(&r, root, 200))

	assert.Equal(t, drawn(lay(root, 200)), kept, "the float above grew wider")
}

// stretchedBy gives a block a height of share times the room its container leaves, a
// calc-size(stretch, size * share).
func stretchedBy(share float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Length{Kind: computed.Stretch, Sized: true, Scale: share}
	}
}

func TestAChildKeptFromBeforeStillChangesWithItsCalcSize(t *testing.T) {
	q := el(dom.Div, stretchedBy(0.5))
	tallBox := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Px(300)
	}
	root := el(dom.Div, tallBox, el(dom.P, block, text("a line")), q)
	var r Retained
	kept := layKept(&r, root, 200)
	require.Equal(t, boxes(lay(root, 200)), boxes(kept))
	h0 := boxOf(kept, q).Size.Y

	restyle(q, stretchedBy(0.25))
	kept = layKept(&r, root, 200)

	assert.Equal(t, boxes(lay(root, 200)), boxes(kept), "as a fresh layout")
	assert.InDelta(t, 150, h0, 0.01)
	assert.InDelta(t, 75, boxOf(kept, q).Size.Y, 0.01, "the share changed under the kept layout")
}

// boxOf is n's box in tr.
func boxOf(tr *box.Tree, n *dom.Node) *box.Box {
	var found *box.Box
	var walk func(b *box.Box)
	walk = func(b *box.Box) {
		if b.Node == n {
			found = b
		}
		for _, c := range b.Children {
			walk(c)
		}
	}
	walk(tr.Root)
	return found
}
