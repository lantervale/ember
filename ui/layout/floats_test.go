package layout //nolint:testpackage // tests the block contexts' unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestABlocksContextIsMadeInTheRoomItsItemHolds(t *testing.T) {
	root := newRootContext()
	root.y, root.insets, root.adjoining = 10, [2]float32{1, 2}, [2]bool{true, false}
	var child blockContext

	allocs := testing.AllocsPerRun(10, func() { root.sub(&child, 5, [2]float32{3, 4}) })

	assert.Zero(t, allocs, "the child context is written in place")
	assert.Same(t, root.bfc, child.bfc, "in the same formatting context")
	assert.Equal(t, float32(15), child.y)
	assert.Equal(t, [2]float32{4, 6}, child.insets)
	assert.Equal(t, child.insets, child.contentInsets)
	assert.Equal(t, negInf, child.floatHeight)
	assert.Equal(t, root.adjoining, child.adjoining)
}

func TestAFloatOfNoWidthStandsAtTheTopBesideOneThatLeavesNoRoom(t *testing.T) {
	edges := [2]float32{}
	tests := map[string]struct {
		wide, side floatSide
		width      float32
		want       point
	}{
		"left past a left one":        {wide: floatLeft, side: floatLeft, want: point{x: 120}},
		"right past a left one":       {wide: floatLeft, side: floatRight, want: point{x: 120}},
		"left over a right one":       {wide: floatRight, side: floatLeft, want: point{}},
		"right at the block's edge":   {wide: floatRight, side: floatRight, want: point{}},
		"less than none past a left":  {wide: floatLeft, side: floatLeft, width: -40, want: point{x: 120}},
		"a width goes under the wide": {wide: floatLeft, side: floatLeft, width: 1, want: point{y: 20}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			floats := newFloatContext()
			floats.width = 100
			floats.place(size{120, 20}, 0, edges, tt.wide, computed.ClearNone)

			got := floats.place(size{tt.width, 12}, 0, edges, tt.side, computed.ClearNone)
			next := floats.place(size{10, 12}, 0, edges, floatLeft, computed.ClearNone)

			assert.Equal(t, tt.want, got)
			assert.GreaterOrEqual(t, next.y, float32(20), "the wide one still leaves no room")
		})
	}
}

func TestAFloatThatLeavesNoRoomLeavesItForABoxOfNoWidth(t *testing.T) {
	type float struct {
		side  floatSide
		width float32
	}
	tests := map[string]struct {
		floats  []float
		margins [2]float32
		want    float32
	}{
		"beside one that leaves some":     {floats: []float{{floatLeft, 90}}, want: 10},
		"past one wider than the block":   {floats: []float{{floatLeft, 120}}, want: 0},
		"over one to the right":           {floats: []float{{floatRight, 120}}, want: 0},
		"a margin past the block's edge":  {floats: []float{{floatLeft, 90}}, margins: [2]float32{130}, want: 0},
		"a margin past the wide float":    {floats: []float{{floatLeft, 120}}, margins: [2]float32{130}, want: -10},
		"a margin past a right float":     {floats: []float{{floatRight, 120}}, margins: [2]float32{10}, want: -10},
		"between floats of the two sides": {floats: []float{{floatLeft, 120}, {floatRight, 40}}, want: -20},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			edges := [2]float32{}
			floats := newFloatContext()
			floats.width = 100
			for _, f := range tt.floats {
				floats.place(size{f.width, 20}, 0, edges, f.side, computed.ClearNone)
			}

			slot := floats.findBFCSlot(0, edges, tt.margins, computed.ClearNone, -1)

			assert.Zero(t, slot.y)
			assert.InDelta(t, tt.want, slot.borderWidth, 0.01)
		})
	}
}

func TestANegativeMarginGivesNoRoomBesideAFloat(t *testing.T) {
	margins := [2]float32{-10, -10}
	edges := [2]float32{}
	beside := func(width float32) bfcSlot {
		floats := newFloatContext()
		floats.width = 100
		floats.place(size{width, 20}, 0, edges, floatRight, computed.ClearNone)

		return floats.findBFCSlot(0, edges, margins, computed.ClearNone, -1)
	}

	narrowed := beside(80)
	assert.Zero(t, narrowed.x)
	assert.InDelta(t, 20, narrowed.borderWidth, 0.01)
	assert.InDelta(t, 20, narrowed.stretchWidth, 0.01)

	touching := newFloatContext()
	touching.width = 100
	touching.place(size{30, 20}, 0, edges, floatLeft, computed.ClearNone)
	slot := touching.findBFCSlot(0, [2]float32{30, 0}, margins, computed.ClearNone, -1)
	assert.InDelta(t, 20, slot.x, 0.01, "a float that ends at the block's edge takes nothing")
	assert.InDelta(t, 90, slot.stretchWidth, 0.01)

	free := beside(0)
	assert.InDelta(t, -10, free.x, 0.01)
	assert.InDelta(t, 120, free.stretchWidth, 0.01)
}

func TestAFloatOfNoHeightHoldsBackTheLinesThatCrossIt(t *testing.T) {
	edges := [2]float32{}
	floats := newFloatContext()
	floats.width = 100
	floats.place(size{30, 12}, 0, edges, floatLeft, computed.ClearNone)
	floats.place(size{100, 0}, 0, edges, floatLeft, computed.ClearNone)

	tests := map[string]struct {
		y, height, room, next float32
	}{
		"a line that ends there":   {y: 3, height: 9, room: 70, next: 12},
		"a line that crosses it":   {y: 9, height: 9, room: 0, next: 12},
		"a line that starts there": {y: 12, height: 9, room: 100, next: none},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, room, next := floats.lineSlot(tt.y, tt.height, edges)

			assert.InDelta(t, tt.room, room, 0.01)
			assert.Equal(t, some(tt.next), some(next))
			if some(tt.next) {
				assert.InDelta(t, tt.next, next, 0.01)
			}
		})
	}
}

func TestABlockSeesTheFloatsOfNoHeight(t *testing.T) {
	before, after := newRootContext(), newRootContext()
	after.place(size{40, 0}, 12, floatLeft, computed.ClearNone, false)

	assert.False(t, before.seenFrom(0).same(after.seenFrom(0)), "its layout is not kept beside one that came")
}
