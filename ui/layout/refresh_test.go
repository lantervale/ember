package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

func TestRefreshFollowsANewScrollOffset(t *testing.T) {
	header := blockOf(10, stickyTop(5))
	body := blockOf(500, nil)
	sc := scrollBox(0, blockOf(20, nil), header, body)
	root := el(dom.Div, block, sc)
	tr := lay(root, 400)
	assert.Equal(t, float32(20), tr.Of[header].Pos.Y)

	dom.Data(sc).SetScroll(geom.V2(0, 50))
	Refresh(tr, root)
	assert.Equal(t, geom.V2(0, 50), tr.Of[sc].Scroll)
	assert.Equal(t, float32(55), tr.Of[header].Pos.Y, "stuck at the new offset")
	assert.Equal(t, float32(30), tr.Of[body].Pos.Y, "in-flow boxes keep their places")

	dom.Data(sc).SetScroll(geom.V2(0, 9999))
	Refresh(tr, root)
	assert.Equal(t, geom.V2(0, 430), tr.Of[sc].Scroll, "clamped to the overflow")
	assert.Equal(t, geom.V2(0, 430), dom.Data(sc).Scroll())
	assert.Equal(t, float32(435), tr.Of[header].Pos.Y,
		"a scroll container's own sticky child stays stuck down its whole overflow")

	dom.Data(sc).SetScroll(geom.V2(0, 0))
	Refresh(tr, root)
	assert.Equal(t, float32(20), tr.Of[header].Pos.Y, "back in the flow")
}

func TestBoxesPlacedFromAboveAScrollerStayPutAsItScrolls(t *testing.T) {
	placed := func(p computed.Position) func(*computed.Computed) {
		return func(st *computed.Computed) {
			st.Position = p
			st.Inset.Top, st.Inset.Left = computed.Px(5), computed.Px(5)
			st.Size.Width = computed.Px(10)
		}
	}
	fixed, abs := blockOf(10, placed(computed.FixedPosition)), blockOf(10, placed(computed.Absolute))
	inner := blockOf(10, placed(computed.Absolute))
	sc := scrollBox(0, blockOf(20, nil), fixed, abs, blockOf(10, func(st *computed.Computed) {
		st.Position = computed.Relative
	}, inner), blockOf(500, nil))
	root := el(dom.Div, func(st *computed.Computed) { st.Display, st.Position = computed.Block, computed.Relative }, sc)
	tr := lay(root, 400)
	at := func(n *dom.Node) float32 { return tr.Of[n].Rect().Y }
	assert.Equal(t, [3]float32{5, 5, 25}, [3]float32{at(fixed), at(abs), at(inner)})

	dom.Data(sc).SetScroll(geom.V2(0, 50))
	assert.True(t, movedIn(tr, root))
	assert.Equal(t, [3]float32{5, 5, -25}, [3]float32{at(fixed), at(abs), at(inner)},
		"a fixed box and one whose containing block is above the scroller stay, one inside scrolls")
}

func TestRefreshMatchesALayout(t *testing.T) {
	build := func(scroll float32) (*dom.Node, *dom.Node, *dom.Node) {
		header := blockOf(10, stickyTop(0))
		sc := scrollBox(scroll, blockOf(30, nil), header, blockOf(300, nil))
		return el(dom.Div, block, sc), sc, header
	}
	root, sc, header := build(0)
	tr := lay(root, 400)
	dom.Data(sc).SetScroll(geom.V2(0, 120))
	Refresh(tr, root)

	fresh, _, freshHeader := build(120)
	want := lay(fresh, 400)
	assert.Equal(t, want.Of[freshHeader].Rect(), tr.Of[header].Rect())
}

func TestRefreshReportsWhetherAnythingMoved(t *testing.T) {
	header := blockOf(10, stickyTop(5))
	sc := scrollBox(0, blockOf(20, nil), header, blockOf(500, nil))
	root := el(dom.Div, block, sc)
	tr := lay(root, 400)
	assert.False(t, movedIn(tr, root), "nothing scrolled")
	dom.Data(sc).SetScroll(geom.V2(0, 50))
	assert.True(t, movedIn(tr, root))
	assert.False(t, movedIn(tr, root), "the same offset again")
}

func TestRefreshVisitsOnlyScrollersAndStickyBoxes(t *testing.T) {
	header := blockOf(10, stickyTop(5))
	sc := scrollBox(0, blockOf(20, nil), header, blockOf(500, nil))
	root := el(dom.Div, block, blockOf(30, nil), sc)
	tr := lay(root, 400)
	assert.True(t, slices.Equal([]*dom.Node{sc, header}, nodesOf(tr.Live)),
		"parents first, so a sticky box sees its scroller's new offset")
}

func nodesOf(bs []*box.Box) []*dom.Node {
	var out []*dom.Node
	for _, b := range bs {
		out = append(out, b.Node)
	}
	return out
}

func TestRefreshSeesAnOffsetWrittenStraightIntoTheBox(t *testing.T) {
	sc := scrollBox(0, blockOf(500, nil))
	root := el(dom.Div, block, sc)
	tr := lay(root, 400)
	dom.Data(sc).SetScroll(geom.V2(0, 40))
	tr.Of[sc].Scroll = geom.V2(0, 40)
	assert.True(t, movedIn(tr, root), "moved since the last refresh, whoever wrote the box")
	assert.False(t, movedIn(tr, root))
}

func TestRefreshTellsAScrollOfTheViewportAloneFromTheRest(t *testing.T) {
	root := scrollingRoot(0, 0, blockOf(2000, nil))
	tr := lay(root, 400)

	dom.Data(root).SetScroll(geom.V2(0, 50))
	moved, viewportOnly := Refresh(tr, root)

	assert.True(t, moved)
	assert.True(t, viewportOnly, "only the viewport's offset changed")

	moved, viewportOnly = Refresh(tr, root)
	assert.False(t, moved, "nothing moved since")
	assert.False(t, viewportOnly)

	held := scrollingRoot(0, 0, blockOf(10, fixedAt(5, 10)), blockOf(2000, nil))
	tr = lay(held, 400)
	dom.Data(held).SetScroll(geom.V2(0, 50))
	moved, viewportOnly = Refresh(tr, held)
	assert.True(t, moved)
	assert.False(t, viewportOnly, "a fixed box stays put, which moves it in the page")

	sc := scrollBox(0, blockOf(500, nil))
	nested := scrollingRoot(0, 0, sc, blockOf(2000, nil))
	tr = lay(nested, 400)
	dom.Data(sc).SetScroll(geom.V2(0, 20))
	moved, viewportOnly = Refresh(tr, nested)
	assert.True(t, moved)
	assert.False(t, viewportOnly, "an element scrolled")
}

// movedIn refreshes tr and reports whether a box moved.
func movedIn(tr *box.Tree, root *dom.Node) bool {
	moved, _ := Refresh(tr, root)
	return moved
}

func TestTheMovesSinceTheLastFrameAreSettledTogether(t *testing.T) {
	root := scrollingRoot(0, 0, blockOf(2000, nil))
	tr := lay(root, 400)

	dom.Data(root).SetScroll(geom.V2(0, 50))
	Refresh(tr, root)
	moved, _ := Refresh(tr, root)
	viewportScrolled, _, shifted := Settle(tr)

	assert.False(t, moved, "the second refresh finds the scroll applied")
	assert.True(t, viewportScrolled, "but the move since the last frame is kept")
	assert.Empty(t, shifted)
	viewportScrolled, _, shifted = Settle(tr)
	assert.False(t, viewportScrolled, "settled")
	assert.Empty(t, shifted)
}

func TestSettleNamesTheBoxesAScrollMoved(t *testing.T) {
	header := blockOf(10, stickyTop(0))
	fixed := blockOf(10, fixedAt(5, 10))
	root := scrollingRoot(0, 0, header, fixed, blockOf(2000, nil))
	tr := lay(root, 400)

	dom.Data(root).SetScroll(geom.V2(0, 50))
	Refresh(tr, root)
	viewportScrolled, scrollerMoved, moved := Settle(tr)

	assert.True(t, viewportScrolled)
	assert.False(t, scrollerMoved, "no scroller of the page scrolled")
	assert.Equal(t, []*dom.Node{header, fixed}, nodesOf(moved),
		"the header stuck and the fixed box held: both moved in the page")
	_, _, moved = Settle(tr)
	assert.Empty(t, moved, "settled")
}
