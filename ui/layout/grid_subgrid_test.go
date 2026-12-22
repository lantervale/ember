package layout //nolint:testpackage // tests the subgrid helpers and the kept layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestSubgridLinesTakeTheGridsNamesAndTheirOwn(t *testing.T) {
	st := computed.Blank()
	st.Subgrid.Width = true
	st.Columns = []computed.TrackRepeat{
		{Count: 1, Names: [][]string{{"a"}}},
		{Count: computed.AutoFill, Names: [][]string{{"r"}, {"s"}}},
		{Count: 1, Names: [][]string{{"z"}}},
	}
	st.Areas = []computed.GridArea{{Name: "p", Row: [2]int{1, 2}, Column: [2]int{2, 3}}}
	g := subgridLines(st, horizontal, &subgridAxis{span: 5, names: map[string][]int{"x": {0, 5}, "a": {3}}})
	assert.Equal(t, map[string][]int{
		"x": {0, 5}, "a": {0, 3}, "r": {1, 3}, "s": {2, 4}, "z": {5}, "p-start": {1}, "p-end": {2},
	}, g.named)

	parent := gridLines{explicit: 4, named: map[string][]int{"c": {1, 3}, "d": {0}, "e": {4}}}
	assert.Equal(t, map[string][]int{"c": {0, 2}, "e": {3}}, parent.within(lineSpan{1, 4}))
}

func TestItemsPastASubgridAreClamped(t *testing.T) {
	cases := map[lineSpan]lineSpan{
		{0, 1}: {0, 1}, {2, 5}: {2, 3}, {4, 6}: {2, 3}, {-3, -1}: {0, 1}, {-1, 2}: {0, 2}, {1, 3}: {1, 3},
	}
	for in, want := range cases {
		assert.Equal(t, want, clampToSubgrid(in, 3), in)
	}
}

func TestASubgridsTracksAreItsGridsWithinItsEdges(t *testing.T) {
	sizes := func(tracks []gridTrack) []float32 {
		var out []float32
		for _, tr := range tracks {
			out = append(out, tr.min.Px)
		}
		return out
	}
	sub := &subgridAxis{span: 3, gap: 10, tracks: []span{{0, 40}, {50, 80}, {90, 150}}}
	assert.Equal(t, []float32{0, 40, 10, 30, 10, 60, 0}, sizes(subgridTracks(sub, span{0, 150}, 10)))
	assert.Equal(t, []float32{0, 35, 10, 30, 10, 45, 0}, sizes(subgridTracks(sub, span{5, 135}, 10)),
		"the first and last start and end within its content box")
	assert.Equal(t, []float32{0, 30, 30, 10, 30, 50, 0}, sizes(subgridTracks(sub, span{0, 150}, 30)),
		"its own gap, centred on the grid's")
	assert.Equal(t, []float32{0, 0, 5, 30, 10, 60, 0}, sizes(subgridTracks(sub, span{45, 150}, 10)),
		"padding past its first track leaves the second where the grid has it")

	narrow := &subgridAxis{span: 3, tracks: []span{{0, 30}, {30, 60}, {60, 90}}}
	wide := subgridTracks(narrow, span{0, 90}, 160)

	assert.Equal(t, []float32{0, 0, 110, 0, 30, -50, 0}, sizes(wide),
		"a gap wider than the tracks leaves them none, and the last one ends at its content box, as Chrome")

	extent := float32(0)
	for _, size := range sizes(wide) {
		extent += size
	}
	assert.InDelta(t, 90, extent, 1e-3, "an item over all its tracks fills its content box, never past it")
}

// subgridPage is a grid of two auto columns and a fixed one, a subgrid over the first two
// holding a label in each, and a label in the third.
func subgridPage() (*dom.Node, *dom.Node, *dom.Node) {
	auto := computed.Track{}
	grid := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.GridDisplay
		st.Columns = []computed.TrackRepeat{{Count: 2, Tracks: []computed.Track{auto}}, {Count: 1,
			Tracks: []computed.Track{{Min: computed.Px(60), Max: computed.Px(60)}}, Before: []string{"last"}}}
		st.Gap = computed.Size[computed.Length]{Width: computed.Px(6), Height: computed.Px(6)}
	})
	sub := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.GridDisplay
		st.Subgrid.Width = true
		st.Column = [2]computed.GridLine{{}, {Span: 2}}
		st.Padding.Left = computed.Px(5)
	}, el(dom.Div, block, text("HH HH")), el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Column = [2]computed.GridLine{{Name: "last"}, {}}
	}, text("HHH")))
	grid.Append(sub, el(dom.Div, block, text("H")))
	return el(dom.Div, block, grid), grid, sub
}

func TestAKeptSubgridFollowsItsGrid(t *testing.T) {
	changes := map[string]func(grid, sub *dom.Node){
		"nothing": func(*dom.Node, *dom.Node) {},
		"the grid's tracks": func(grid, _ *dom.Node) {
			restyle(grid, func(st *computed.Computed) {
				st.Columns = []computed.TrackRepeat{{Count: 1, Tracks: []computed.Track{{Min: computed.Px(90),
					Max: computed.Px(90)}}},
					{Count: 2, Tracks: []computed.Track{{}}}}
			})
		},
		"the grid's gap": func(grid, _ *dom.Node) {
			restyle(grid, func(st *computed.Computed) { st.Gap.Width = computed.Px(20) })
		},
		"the grid's names": func(grid, _ *dom.Node) {
			restyle(grid, func(st *computed.Computed) { st.Columns[1].Before = nil })
		},
		"the subgrid's padding": func(_, sub *dom.Node) {
			restyle(sub, func(st *computed.Computed) { st.Padding.Left = computed.Px(30) })
		},
		"a label in the subgrid": func(_, sub *dom.Node) { sub.Children()[0].Children()[0].SetText("HHHHHHH") },
		"the subgrid no more": func(_, sub *dom.Node) {
			restyle(sub, func(st *computed.Computed) { st.Subgrid.Width = false })
		},
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			root, grid, sub := subgridPage()
			var r Retained
			layKept(&r, root, 400)
			change(grid, sub)
			kept := boxes(layKept(&r, root, 400))
			assert.Equal(t, boxes(lay(root, 400)), kept)
		})
	}
}

func TestASubgridsAxesLieAlongItsGridsByTheirFrames(t *testing.T) {
	htb, rtl := gridFrame{mode: computed.HorizontalTB}, gridFrame{mode: computed.HorizontalTB, rtl: true}
	vrl, vlr := gridFrame{mode: computed.VerticalRL}, gridFrame{mode: computed.VerticalLR}
	vlrRTL, slr := gridFrame{mode: computed.VerticalLR, rtl: true}, gridFrame{mode: computed.SidewaysLR}
	type along struct {
		a    axis
		back bool
	}
	cases := []struct {
		own, grid gridFrame
		h, v      along
	}{
		{htb, htb, along{horizontal, false}, along{vertical, false}},
		{rtl, htb, along{horizontal, true}, along{vertical, false}},
		{rtl, rtl, along{horizontal, false}, along{vertical, false}},
		{vrl, htb, along{vertical, true}, along{horizontal, false}},
		{vlr, htb, along{vertical, false}, along{horizontal, false}},
		{vlrRTL, htb, along{vertical, false}, along{horizontal, true}},
		{htb, vrl, along{vertical, false}, along{horizontal, true}},
		{slr, vlr, along{horizontal, true}, along{vertical, false}},
	}
	for _, c := range cases {
		a, back := c.own.from(c.grid, horizontal)
		assert.Equal(t, c.h, along{a, back}, "%v in %v, the grid's columns", c.own, c.grid)
		a, back = c.own.from(c.grid, vertical)
		assert.Equal(t, c.v, along{a, back}, "%v in %v, the grid's rows", c.own, c.grid)
	}
}

func TestReversedSubgridLinesAndTracksCountFromTheOtherEnd(t *testing.T) {
	assert.Equal(t, map[string][]int{"a": {1, 3}, "b": {0}},
		reverseNames(map[string][]int{"a": {0, 2}, "b": {3}}, 3))
	assert.Equal(t, []span{{0, 50}, {60, 90}, {100, 140}},
		reverseSpans([]span{{0, 40}, {50, 80}, {90, 140}}))
}
