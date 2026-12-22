package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// page is a column of rows, each a label and a padded button, as a list in a game menu.
func page() (*dom.Node, []*dom.Node) {
	col := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Direction = computed.Column
		st.Gap.Height = computed.Px(4)
	})
	var rows []*dom.Node
	for i := range 20 {
		r := el(dom.Div, func(st *computed.Computed) { st.Display = computed.FlexDisplay; st.Gap.Width = computed.Px(8) },
			el(dom.Span, nil, text(fmt.Sprint("tile ", i))),
			el(dom.Button, func(st *computed.Computed) {
				st.Display = computed.InlineBlock
				st.Padding = computed.All(computed.Px(4))
			},
				text("Edit")))
		rows = append(rows, r)
		col.Append(r)
	}
	return el(dom.Div, block, el(dom.P, block, text("HH HH HHH")), col), rows
}

// restyle changes e's style as css does: a new value, e flagged DirtyLayout and its
// ancestors DirtyDescendant.
func restyle(e *dom.Node, edit func(*computed.Computed)) {
	st := dom.Data(e).Style.Clone()
	edit(st)
	dom.Data(e).Style = st
	dom.Data(e).Dirty |= dom.DirtyLayout
	for p := e.Parent(); p != nil; p = p.Parent() {
		dom.Data(p).Dirty |= dom.DirtyDescendant
	}
}

// boxes lists every box of tr with its node, in order, for comparing two layouts.
func boxes(tr *box.Tree) []string {
	var out []string
	var walk func(b *box.Box, depth int)
	walk = func(b *box.Box, depth int) {
		var lines []box.Fragment
		lines = append(lines, b.Lines...)
		out = append(out,
			fmt.Sprintf("%d %v %v %v %v %v %v", depth, b.Kind, b.Rect(), b.Content, b.Scrollbar, lines, b.Fragments))
		for _, c := range b.Children {
			walk(c, depth+1)
		}
	}
	walk(tr.Root, 0)
	return out
}

func layKept(r *Retained, root *dom.Node, w float32) *box.Tree {
	return Layout(root, geom.V2(w, 600), ahemFonts{}, Retain(r))
}

func TestAKeptLayoutMatchesAFreshOneAfterEachChange(t *testing.T) {
	changes := map[string]func(root *dom.Node, rows []*dom.Node){
		"nothing":        func(*dom.Node, []*dom.Node) {},
		"a label's text": func(_ *dom.Node, rows []*dom.Node) { rows[7].Children()[0].SetText("a much longer label") },
		"a button's padding": func(_ *dom.Node, rows []*dom.Node) {
			restyle(rows[3].Children()[1], func(st *computed.Computed) { st.Padding = computed.All(computed.Px(9)) })
		},
		"a row added":   func(_ *dom.Node, rows []*dom.Node) { rows[0].Parent().Append(el(dom.Div, block, text("new row"))) },
		"a row removed": func(_ *dom.Node, rows []*dom.Node) { rows[5].Parent().Remove(rows[5]) },
		"a row moved":   func(_ *dom.Node, rows []*dom.Node) { rows[0].Parent().Append(rows[2]) },
		"the paragraph": func(root *dom.Node, _ []*dom.Node) { root.Children()[0].Children()[0].SetText("HHHHHHHH HH") },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			root, rows := page()
			var r Retained
			layKept(&r, root, 300)
			change(root, rows)
			kept := boxes(layKept(&r, root, 300))
			assert.Equal(t, boxes(lay(root, 300)), kept)
		})
	}
}

func TestAKeptLayoutFollowsTheViewport(t *testing.T) {
	root, _ := page()
	var r Retained
	layKept(&r, root, 300)
	kept := boxes(layKept(&r, root, 120))
	assert.Equal(t, boxes(lay(root, 120)), kept)
	kept = boxes(layKept(&r, root, 300))
	assert.Equal(t, boxes(lay(root, 300)), kept)
}

func TestAChangeInOneRowLaysOutOnlyItsPath(t *testing.T) {
	root, rows := page()
	var r Retained
	layKept(&r, root, 300)
	before := map[*dom.Node]*node{}
	for _, row := range rows {
		before[row] = r.nodes[row]
	}
	restyle(rows[3].Children()[1], func(st *computed.Computed) { st.Padding = computed.All(computed.Px(5)) })
	layKept(&r, root, 300)
	for i, row := range rows {
		n := r.nodes[row]
		require.NotNil(t, n)
		if i == 3 {
			assert.Same(t, before[row], n, "the row of the change is built again in its own node")
			assert.Equal(t, r.gen, n.performed, "and laid out again")
			continue
		}
		assert.Same(t, before[row], n, "row %d keeps its node", i)
		assert.NotEqual(t, r.gen, n.performed, "row %d is not laid out again", i)
	}
}

func TestAKeptTableMatchesAFreshOneAfterItsRowsMove(t *testing.T) {
	var rows []*dom.Node
	body := el(dom.Tbody, nil)
	for _, name := range []string{"walls", "floor", "props"} {
		r := row(cell(name), cell("HH"))
		rows = append(rows, r)
		body.Append(r)
	}
	root := el(dom.Div, block, table(body))
	var r Retained
	layKept(&r, root, 300)
	body.Append(rows[0])
	kept := boxes(layKept(&r, root, 300))
	assert.Equal(t, boxes(lay(root, 300)), kept)
}

func scroller20() (*dom.Node, *dom.Node, []*dom.Node) {
	_, rows := page()
	col := rows[0].Parent()
	sc := el(dom.Div, autoBox(200, 100), col)
	return el(dom.Div, block, sc), sc, rows
}

func TestAKeptScrollerKeepsItsBarWhileItOverflows(t *testing.T) {
	root, sc, rows := scroller20()
	var r Retained
	layKept(&r, root, 300)
	require.Equal(t, geom.Vec2{X: 15}, r.of[sc].Scrollbar)
	restyle(rows[4].Children()[1], func(st *computed.Computed) { st.Padding = computed.All(computed.Px(6)) })
	kept := boxes(layKept(&r, root, 300))
	assert.Equal(t, boxes(lay(root, 300)), kept)
	assert.NotEqual(t, r.gen, r.nodes[rows[9]].performed, "the other rows keep their layout under the same bar")
}

func TestAKeptScrollerDropsItsBarOnceItFits(t *testing.T) {
	root, sc, rows := scroller20()
	var r Retained
	layKept(&r, root, 300)
	for _, row := range rows[2:] {
		row.Parent().Remove(row)
	}
	kept := layKept(&r, root, 300)
	assert.Zero(t, kept.Of[sc].Scrollbar)
	assert.Equal(t, boxes(lay(root, 300)), boxes(kept))
}

func TestAChangedCellOfABaselineRowAloneIsLaidOutAgain(t *testing.T) {
	var cells []*dom.Node
	grid := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.GridDisplay
		st.AlignItems = computed.AlignBaseline
		st.Columns = []computed.TrackRepeat{{Count: 3, Tracks: []computed.Track{{Min: computed.Px(80),
			Max: computed.Px(80)}}}}
	})
	for i := range 9 {
		c := el(dom.Div, func(st *computed.Computed) { st.Padding.Top = computed.Px(float32(i % 3 * 3)) },
			text(fmt.Sprint("cell ", i)))
		cells = append(cells, c)
		grid.Append(c)
	}
	root := el(dom.Div, block, grid)
	var r Retained
	layKept(&r, root, 300)
	layKept(&r, root, 300)
	restyle(cells[4], func(st *computed.Computed) { st.Padding.Top = computed.Px(9) })
	kept := boxes(layKept(&r, root, 300))
	for i, c := range cells {
		if i == 4 {
			continue
		}
		assert.NotEqual(t, r.gen, r.nodes[c].performed, "cell %d keeps its probe and its layout", i)
	}
	assert.Equal(t, boxes(lay(root, 300)), kept, "and the grid lays out as a fresh one, the row on its new baseline")
}

func TestAKeptLayoutWritesItsListsInTheRoomOfTheLast(t *testing.T) {
	root, rows := page()
	var r Retained
	first := layKept(&r, root, 300)
	require.NotEmpty(t, first.Written)
	room := &first.Written[0]
	restyle(rows[3].Children()[1], func(st *computed.Computed) { st.Padding = computed.All(computed.Px(5)) })
	second := layKept(&r, root, 300)

	require.NotEmpty(t, second.Written)
	assert.Same(t, room, &second.Written[0], "the list of the nodes written is kept for its room")
	assert.Contains(t, second.Written, rows[3].Children()[1], "and lists what this layout wrote")
	assert.Less(t, len(second.Written), len(first.Written), "the path to the change alone")

	col := rows[4].Parent()
	col.Remove(rows[4])
	dom.Data(col).Dirty |= dom.DirtyLayout
	for p := col.Parent(); p != nil; p = p.Parent() {
		dom.Data(p).Dirty |= dom.DirtyDescendant
	}
	third := layKept(&r, root, 300)
	assert.Contains(t, third.Dropped, rows[4], "the nodes dropped are listed the same way")
	dropped := &third.Dropped[0]
	restyle(rows[3].Children()[1], func(st *computed.Computed) { st.Padding = computed.All(computed.Px(6)) })
	fourth := layKept(&r, root, 300)
	assert.Empty(t, fourth.Dropped)
	assert.Same(t, dropped, &fourth.Dropped[:1][0], "its room kept too")
}

func TestAKeptParagraphWritesItsRunsInTheRoomOfTheLastWrite(t *testing.T) {
	root, _ := page()
	prose := root.Children()[0]
	var r Retained
	layKept(&r, root, 300)
	c := r.nodes[prose].inline
	require.NotNil(t, c)
	require.NotEmpty(t, c.parts.runRects)
	room := &c.parts.runRects[0]
	layKept(&r, root, 280)

	c = r.nodes[prose].inline
	require.NotNil(t, c)
	assert.Equal(t, r.gen, r.nodes[prose].performed, "the narrower page lays the paragraph out again")
	assert.Same(t, room, &c.parts.runRects[0], "its runs' rectangles written in the room of the last write")
	assert.Len(t, c.parts.runSeen, len(c.runs))
}

func TestAKeptParagraphBreaksItsLinesAgainInTheRoomOfTheLast(t *testing.T) {
	root, _ := page()
	prose := root.Children()[0]
	var r Retained
	layKept(&r, root, 300)
	c := r.nodes[prose].inline
	require.NotNil(t, c)
	require.NotEmpty(t, c.broken)
	room := &c.broken[0]
	layKept(&r, root, 280)

	c = r.nodes[prose].inline
	require.NotNil(t, c)
	assert.Equal(t, float32(280), c.brokenAt, "the narrower page breaks the paragraph again")
	assert.Same(t, room, &c.broken[0], "in the room of the lines it replaces")
}

func TestAKeptBlockBuildsItsItemsInTheRoomOfTheLastLayout(t *testing.T) {
	first := el(dom.P, block, text("HH HH"))
	second := el(dom.P, block, text("HHH"))
	parent := el(dom.Div, block, first, second)
	root := el(dom.Div, block, el(dom.P, block, text("H")), parent)
	var r Retained
	layKept(&r, root, 300)
	n := r.nodes[parent]
	require.NotNil(t, n)
	require.Len(t, n.items, 2)
	room, refs := &n.items[0], &n.itemRefs[0]
	restyle(second, func(st *computed.Computed) { st.Padding = computed.All(computed.Px(5)) })
	layKept(&r, root, 300)

	require.Same(t, n, r.nodes[parent], "the parent, on the path to the change, keeps its node")
	assert.Equal(t, r.gen, n.performed, "and is laid out again")
	assert.Same(t, room, &n.items[0], "its items built in the room of the last layout's")
	assert.Same(t, refs, &n.itemRefs[0])
	assert.Same(t, r.nodes[first], n.items[0].node)
}

func TestAParagraphThatDidNotWrapKeepsItsLinesAtAWidthItFits(t *testing.T) {
	short := el(dom.P, block, text("HH HH"))
	long := el(dom.P, block, text("HHHHHHHHHH HHHHHHHHHH HHHHHHHHH"))
	pre := el(dom.P, func(st *computed.Computed) { block(st); st.WhiteSpace = computed.Pre }, text("HH HH\nH H\nHHH"))
	root := el(dom.Div, block, short, long, pre)
	var r Retained
	layKept(&r, root, 300)
	lines := func(e *dom.Node) []line { return r.nodes[e].inline.broken }
	require.Len(t, lines(short), 1)
	require.Len(t, lines(long), 2, "310 px of text wrap at 300")
	require.Len(t, lines(pre), 3)
	shortRoom, preRoom := &lines(short)[0], &lines(pre)[0]

	layKept(&r, root, 280)
	assert.Same(t, shortRoom, &lines(short)[0], "the short paragraph keeps its line")
	assert.Equal(t, float32(280), r.nodes[short].inline.brokenAt)
	assert.Equal(t, float32(280), lines(short)[0].avail, "its room moved to the new width")
	assert.Same(t, preRoom, &lines(pre)[0], "the forced lines are kept too")
	assert.Len(t, lines(long), 2)

	layKept(&r, root, 320)
	assert.Len(t, lines(long), 1, "the paragraph that wrapped is broken again at a width it fits")
	assert.Equal(t, float32(320), lines(pre)[2].avail)
	assert.Equal(t, float32(320), r.nodes[long].inline.brokenAt)
}
