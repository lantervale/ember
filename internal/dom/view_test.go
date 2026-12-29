package dom_test

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDrawnGivesTheGeneratedBoxesRoundTheChildren(t *testing.T) {
	n, one, two := dom.NewElement(dom.Div), dom.NewText("one"), dom.NewElement(dom.P)
	n.Append(one, two)
	assert.Equal(t, []*dom.Node{one, two}, slices.Collect(dom.Drawn(n)))

	data := dom.Data(n)
	data.Before = dom.NewGenerated(n, dom.Before)
	data.After = dom.NewGenerated(n, dom.After)
	data.SetBackdrop(dom.NewGenerated(n, dom.Backdrop))
	tip := dom.NewElement(dom.Div)
	dom.Carry(n, tip)

	want := []*dom.Node{data.Backdrop(), data.Before, one, two, data.After, tip}
	assert.Equal(t, want, slices.Collect(dom.Drawn(n)))
	for _, c := range want {
		assert.Same(t, n, dom.DrawnIn(c))
	}
}

func TestTheSummaryOfADetailsIsDrawnFirst(t *testing.T) {
	n := dom.NewElement(dom.Details)
	text, first, second := dom.NewText("text"), dom.NewElement(dom.Summary), dom.NewElement(dom.Summary)
	n.Append(text, first, second)

	assert.Equal(t, []*dom.Node{first, text, second}, slices.Collect(dom.Drawn(n)))
	assert.Equal(t, []*dom.Node{first, text, second}, slices.Collect(dom.Shown(n)))
	assert.Equal(t, []*dom.Node{text, first, second}, n.Children(), "the tree is as written")
}

func TestAWalkOfWhatIsDrawnStopsWhereAsked(t *testing.T) {
	n := dom.NewElement(dom.Div)
	n.Append(dom.NewText("one"), dom.NewText("two"))
	dom.Data(n).Before = dom.NewGenerated(n, dom.Before)
	dom.Data(n).After = dom.NewGenerated(n, dom.After)
	dom.Carry(n, dom.NewElement(dom.Div))

	all := slices.Collect(dom.Drawn(n))
	require.Len(t, all, 5)
	for stop := range all {
		var seen []*dom.Node
		for c := range dom.Drawn(n) {
			seen = append(seen, c)
			if len(seen) == stop+1 {
				break
			}
		}
		assert.Equal(t, all[:stop+1], seen)
	}
}

func TestSameDrawnToldFromAnyOther(t *testing.T) {
	n := dom.NewElement(dom.Div)
	one, two := dom.NewText("one"), dom.NewText("two")
	n.Append(one, two)
	kept := slices.Collect(dom.Drawn(n))
	assert.True(t, dom.SameDrawn(n, kept))

	assert.False(t, dom.SameDrawn(n, kept[:1]), "one less")
	assert.False(t, dom.SameDrawn(n, []*dom.Node{two, one}), "another order")
	assert.False(t, dom.SameDrawn(n, []*dom.Node{one, two, one}), "one more")

	tip := dom.NewElement(dom.Div)
	dom.Carry(n, tip)
	assert.False(t, dom.SameDrawn(n, kept), "something carried")
	dom.Drop(tip)
	assert.True(t, dom.SameDrawn(n, kept))
}

func TestWhatANodeCarriesIsNotInItsTree(t *testing.T) {
	n, child, tip := dom.NewElement(dom.Div), dom.NewElement(dom.P), dom.NewElement(dom.Div)
	n.Append(child)
	dom.Carry(n, tip)

	assert.Equal(t, []*dom.Node{child}, n.Children())
	assert.Equal(t, -1, dom.PlaceOf(tip))
	dom.Walk(n, func(c *dom.Node) bool {
		assert.NotSame(t, tip, c)
		return true
	})
	assert.Equal(t, []*dom.Node{tip}, dom.Carried(n))

	dom.Drop(tip)
	assert.Empty(t, dom.Carried(n))
	assert.Nil(t, tip.Parent())
	dom.Drop(tip)
	dom.Drop(child)
	assert.Same(t, n, child.Parent(), "Drop leaves a child where it is")
}

func TestCarryingMarksWhatIsToStyleAndLayOut(t *testing.T) {
	n, tip := dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	data := dom.Data(n)
	data.Dirty = 0

	dom.Carry(n, tip)
	assert.NotZero(t, dom.Data(tip).Dirty&dom.DirtyStyle)
	assert.Equal(t, dom.DirtyLayout|dom.DirtyDescendant, data.Dirty, "none of its children is to style again")

	data.Dirty = 0
	dom.Drop(tip)
	assert.Equal(t, dom.DirtyLayout, data.Dirty)
}

func TestAWalkOfWhatIsDrawnAllocatesNothing(t *testing.T) {
	n := dom.NewElement(dom.Div)
	for range 8 {
		n.Append(dom.NewElement(dom.P), dom.NewText("text"))
	}
	dom.Data(n).Before = dom.NewGenerated(n, dom.Before)
	seen := 0
	allocated := testing.AllocsPerRun(100, func() {
		for c := range dom.Drawn(n) {
			if c.IsText() {
				seen++
			}
		}
	})

	assert.Zero(t, allocated)
	assert.Positive(t, seen)
}

func TestWhatIsCarriedElsewhereIsStyledAgainWhole(t *testing.T) {
	one, two, tip := dom.NewElement(dom.Div), dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	dom.Carry(one, tip)
	data := dom.Data(tip)
	data.Style = computed.Initial()
	data.Settle(false)
	data.Dirty = 0

	dom.Drop(tip)
	dom.Carry(two, tip)
	assert.NotZero(t, data.Dirty&dom.DirtyTree)
}

func TestDrawnBeforeFollowsWhatIsDrawnInsideEachNode(t *testing.T) {
	root, one, two, held := dom.NewElement(dom.Div), dom.NewElement(dom.P), dom.NewElement(dom.P), dom.NewText("held")
	one.Append(held)
	root.Append(one, two)
	before, after := dom.NewGenerated(root, dom.Before), dom.NewGenerated(root, dom.After)
	dom.Data(root).Before, dom.Data(root).After = before, after
	order := []*dom.Node{root, before, one, held, two, after}

	for i, a := range order {
		for j, b := range order {
			assert.Equal(t, i < j, dom.DrawnBefore(a, b), "%d and %d", i, j)
		}
	}
	assert.False(t, dom.DrawnBefore(root, dom.NewElement(dom.Div)), "one of another tree")
}
