package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// multicol is a multi-column container 400 wide of count columns 20 apart: columns of
// 190 at 0 and 210 when there are two.
func multicol(count int, edit func(*computed.Computed), children ...*dom.Node) *dom.Node {
	return el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Px(400)
		st.ColumnCount = count
		st.Gap.Width = computed.Px(20)
		if edit != nil {
			edit(st)
		}
	}, children...)
}

// para is a paragraph of n lines, each 10 high.
func para(n int, edit func(*computed.Computed)) *dom.Node {
	ls := make([]string, n)
	for i := range ls {
		ls[i] = "H"
	}
	return el(dom.P, func(st *computed.Computed) {
		st.Display, st.WhiteSpace = computed.Block, computed.Pre
		if edit != nil {
			edit(st)
		}
	}, text(strings.Join(ls, "\n")))
}

func marginBottom5(st *computed.Computed) { st.Margin.Bottom = computed.Px(5) }

func highBox(h float32) func(*computed.Computed) {
	return func(st *computed.Computed) { st.Display, st.Size.Height = computed.Block, computed.Px(h) }
}

// parts are b's parts in the root's space, the box itself when columns don't cut it.
func parts(b *box.Box) []geom.Rect {
	r := b.Rect()
	if !b.Broken {
		return []geom.Rect{r}
	}
	out := make([]geom.Rect, len(b.Fragments))
	for i, f := range b.Fragments {
		out[i] = geom.Rect{X: r.X + f.X, Y: r.Y + f.Y, W: f.W, H: f.H}
	}
	return out
}

func TestUsedColumnCountAndWidth(t *testing.T) {
	cases := []struct {
		count      int
		width      computed.Length
		avail, gap float32
		wantCount  int
		wantWidth  float32
		why        string
	}{
		{2, computed.Length{}, 400, 20, 2, 190, "a count shares the room less the gaps"},
		{0, computed.Px(90), 400, 20, 3, 120, "a width gives as many columns as fit, widened to fill"},
		{3, computed.Px(150), 400, 20, 2, 190, "a count is the most columns a width may give"},
		{3, computed.Px(100), 400, 16, 3, 122.666664, "both, the count fitting"},
		{0, computed.Px(500), 400, 20, 1, 400, "a width wider than the room is one column of the room"},
		{4, computed.Length{}, 30, 20, 4, 0, "columns never go under zero"},
	}
	for _, c := range cases {
		st := computed.Initial()
		st.ColumnCount, st.ColumnWidth = c.count, c.width
		n, w := usedColumns(st, c.avail, c.gap)
		assert.Equal(t, c.wantCount, n, c.why)
		assert.InDelta(t, c.wantWidth, w, 0.001, c.why)
	}
}

func TestAColumnGapIsOneEmByDefault(t *testing.T) {
	p := para(4, nil)
	m := multicol(2, func(st *computed.Computed) { st.Gap.Width = computed.Length{} }, p)
	tr := lay(m, 600)
	assert.Equal(t, []geom.Rect{{W: 195, H: 20}, {X: 205, W: 195, H: 20}}, parts(tr.Of[p]), "the font is 10px")
}

func TestColumnsBalanceBetweenBlocks(t *testing.T) {
	a, b, c := para(3, marginBottom5), para(3, marginBottom5), para(5, marginBottom5)
	m := multicol(2, nil, a, b, c)
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{W: 400, H: 65}, tr.Of[m].Rect(),
		"125 shared by two, grown by the 5 the second paragraph lacks")
	assert.Equal(t, geom.Rect{W: 190, H: 30}, tr.Of[a].Rect())
	assert.Equal(t, geom.Rect{Y: 35, W: 190, H: 30}, tr.Of[b].Rect())
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 50}, tr.Of[c].Rect())
	assert.Equal(t, &box.Columns{Width: 190, Gap: 20, Rows: []box.ColumnRow{{Count: 2, Height: 65}}}, tr.Of[m].Columns)
}

func TestAMarginAtAColumnBreakIsDropped(t *testing.T) {
	margins := func(st *computed.Computed) { st.Margin.Top, st.Margin.Bottom = computed.Px(5), computed.Px(5) }
	a, b := para(3, margins), para(3, margins)
	m := multicol(2, nil, a, b)
	tr := lay(m, 600)
	assert.Equal(t, float32(37.5), tr.Of[m].Size.Y, "the flow, its last margin too, shared by two")
	assert.Equal(t, geom.Rect{Y: 5, W: 190, H: 30}, tr.Of[a].Rect(), "the first column keeps the margin it starts with")
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 30}, tr.Of[b].Rect(), "the margins at the break are gone")
}

func TestAParagraphBreaksBetweenLines(t *testing.T) {
	p := para(7, marginBottom5)
	m := multicol(2, nil, p)
	tr := lay(m, 600)
	b := tr.Of[p]
	assert.Equal(t, geom.Rect{W: 400, H: 40}, b.Rect(), "the box is its parts' union")
	assert.Equal(t, []geom.Rect{{W: 190, H: 40}, {X: 210, W: 190, H: 30}}, parts(b))
	want := []fragmentAt{
		{"H", 0, 0}, {"H", 0, 10}, {"H", 0, 20}, {"H", 0, 30}, {"H", 210, 0}, {"H", 210, 10}, {"H", 210, 20},
	}
	assert.Equal(t, want, fragments(b), "four lines, then three at the top of the second column")
}

func TestTextOfTheContainerItselfFillsColumns(t *testing.T) {
	m := multicol(2, func(st *computed.Computed) { st.WhiteSpace = computed.Pre }, text("H\nH\nH\nH"))
	tr := lay(m, 600)
	assert.Equal(t, float32(20), tr.Of[m].Size.Y)
	assert.Equal(t, []fragmentAt{{"H", 0, 0}, {"H", 0, 10}, {"H", 210, 0}, {"H", 210, 10}}, fragments(tr.Of[m]))
}

func TestABoxCutByAColumnFillsItToItsEnd(t *testing.T) {
	p := para(6, func(st *computed.Computed) {
		st.Padding = computed.All(computed.Px(2))
		st.Border = computed.Sides[float32]{Top: 1, Right: 1, Bottom: 1, Left: 1}
		st.Margin.Bottom = computed.Px(5)
	})
	m := multicol(2, nil, p)
	tr := lay(m, 600)
	assert.Equal(t, float32(35.5), tr.Of[m].Size.Y, "71 shared by two")
	assert.Equal(t, []geom.Rect{{W: 190, H: 35.5}, {X: 210, W: 190, H: 33}}, parts(tr.Of[p]),
		"three lines under the top edges, to the column's end; three lines and the bottom edges")
}

func TestEmptyRoomIsCutAnywhere(t *testing.T) {
	d := el(dom.Div, highBox(130))
	m := multicol(2, nil, d)
	tr := lay(m, 600)
	assert.Equal(t, []geom.Rect{{W: 190, H: 65}, {X: 210, W: 190, H: 65}}, parts(tr.Of[d]))
	a, e, c := para(3, marginBottom5), el(dom.Div, highBox(25)), para(2, marginBottom5)
	m = multicol(2, nil, a, e, c)
	tr = lay(m, 600)
	assert.Equal(t, float32(42.5), tr.Of[m].Size.Y)
	assert.Equal(t, []geom.Rect{{Y: 35, W: 190, H: 7.5}, {X: 210, W: 190, H: 17.5}}, parts(tr.Of[e]))
	assert.Equal(t, geom.Rect{X: 210, Y: 17.5, W: 190, H: 20}, tr.Of[c].Rect())
}

func TestOrphansAndWidows(t *testing.T) {
	heights := func(m *dom.Node, p *dom.Node) (float32, []float32) {
		tr := lay(m, 600)
		var hs []float32
		for _, r := range parts(tr.Of[p]) {
			hs = append(hs, r.H)
		}
		return tr.Of[m].Size.Y, hs
	}
	p := para(5, nil)
	h, hs := heights(multicol(2, nil, p), p)
	assert.Equal(t, float32(30), h)
	assert.Equal(t, []float32{30, 20}, hs, "three lines and two")

	p = para(3, nil)
	h, hs = heights(multicol(2, nil, p), p)
	assert.Equal(t, float32(20), h)
	assert.Equal(t, []float32{20, 10}, hs, "three lines can't leave two and take two: the break is made anyway")

	p = para(3, func(st *computed.Computed) { st.Margin.Top, st.Margin.Bottom = computed.Px(5), computed.Px(5) })
	h, hs = heights(multicol(2, nil, p), p)
	assert.Equal(t, float32(25), h, "the columns grow past the margins rather than leave one line")
	assert.Equal(t, []float32{20, 10}, hs)

	p = para(7, nil)
	h, hs = heights(multicol(3, nil, p), p)
	assert.Equal(t, float32(30), h)
	assert.Equal(t, []float32{30, 30, 20}, hs, "the second column gives a line up so the last takes two")

	p = para(5, nil)
	_, hs = heights(multicol(4, nil, p), p)
	assert.Equal(t, []float32{20, 20, 10}, hs, "a column never keeps fewer than orphans to feed widows")

	a, p := para(2, nil), para(3, nil)
	h, hs = heights(multicol(2, nil, a, p), p)
	assert.Equal(t, float32(30), h, "the paragraph goes to the next column whole")
	assert.Equal(t, []float32{30}, hs)

	a, p = para(1, nil), para(6, func(st *computed.Computed) { st.Orphans = 4 })
	m := multicol(2, func(st *computed.Computed) { st.Size.Height, st.ColumnFillAuto = computed.Px(40), true }, a, p)
	_, hs = heights(m, p)
	assert.Equal(t, []float32{40, 20}, hs, "three lines would fit under the first, four orphans take them all along")
}

func TestMonolithicBoxesAreNotCut(t *testing.T) {
	scroller := el(dom.Div, func(st *computed.Computed) {
		highBox(35)(st)
		st.Overflow.Height = computed.Hidden
	})
	a, c := para(2, nil), para(1, nil)
	m := multicol(2, nil, a, scroller, c)
	tr := lay(m, 600)
	assert.Equal(t, float32(45), tr.Of[m].Size.Y, "65 shared by two holds neither; the least more room does")
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 35}, tr.Of[scroller].Rect())
	assert.Equal(t, geom.Rect{X: 210, Y: 35, W: 190, H: 10}, tr.Of[c].Rect())

	avoid := para(4, func(st *computed.Computed) { st.BreakInsideAvoid = true })
	a, c = para(2, nil), para(2, nil)
	m = multicol(2, nil, a, avoid, c)
	tr = lay(m, 600)
	assert.Equal(t, float32(60), tr.Of[m].Size.Y)
	assert.Equal(t, geom.Rect{Y: 20, W: 190, H: 40}, tr.Of[avoid].Rect(), "break-inside: avoid keeps the lines together")
	assert.False(t, tr.Of[avoid].Broken)
}

func TestARowStartsWhereItFitsThoughABoxInItIsTooTallUnderItsMargin(t *testing.T) {
	tall := el(dom.Div, func(st *computed.Computed) {
		highBox(120)(st)
		st.Overflow.Height = computed.Hidden
		st.BreakBefore = computed.BreakColumn
		st.Margin.Top = computed.Px(10)
	})
	first := el(dom.Div, highBox(20))
	item := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block }, first, tall)
	row := el(dom.Div, func(st *computed.Computed) { st.Display = computed.FlexDisplay }, item, el(dom.Div, highBox(10)))
	m := multicol(2, func(st *computed.Computed) {
		st.Size.Height = computed.Px(80)
		st.ColumnFillAuto = true
	}, el(dom.Div, highBox(50)), row)

	tr := lay(m, 600)

	assert.Equal(t, float32(0), tr.Of[first].Rect().X)
	assert.Equal(t, float32(50), tr.Of[first].Rect().Y)
	assert.Equal(t, float32(210), tr.Of[tall].Rect().X)
}

func TestBalancedColumnsHoldABoxOfNothingButEdgesUnderItsMargin(t *testing.T) {
	edged := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Margin.Top = computed.Px(9)
		st.Padding.Top = computed.Px(1)
		st.Padding.Bottom = computed.Px(9)
	})
	m := multicol(3, nil, edged)

	tr := lay(m, 600)

	assert.Equal(t, float32(19), tr.Of[m].Size.Y)
	assert.False(t, tr.Of[edged].Broken)
}

func TestForcedAndAvoidedBreaks(t *testing.T) {
	a := para(1, nil)
	b := para(3, func(st *computed.Computed) { st.BreakBefore, st.Margin.Top = computed.BreakColumn, computed.Px(5) })
	c := para(1, nil)
	m := multicol(2, nil, a, b, c)
	tr := lay(m, 600)
	assert.Equal(t, float32(45), tr.Of[m].Size.Y)
	assert.Equal(t, geom.Rect{X: 210, Y: 5, W: 190, H: 30}, tr.Of[b].Rect(), "a forced break keeps the margin after it")
	assert.Equal(t, geom.Rect{X: 210, Y: 35, W: 190, H: 10}, tr.Of[c].Rect())

	h := para(1, func(st *computed.Computed) { st.BreakAfter = computed.BreakAvoid })
	a, c = para(4, nil), para(5, nil)
	m = multicol(2, nil, a, h, c)
	tr = lay(m, 600)
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 10}, tr.Of[h].Rect(),
		"break-after: avoid takes the heading with what follows")
}

func TestADefiniteHeightAndColumnFill(t *testing.T) {
	high := func(h float32, fill bool) func(*computed.Computed) {
		return func(st *computed.Computed) { st.Size.Height, st.ColumnFillAuto = computed.Px(h), fill }
	}
	p := para(6, nil)
	m := multicol(2, high(50, false), p)
	tr := lay(m, 600)
	assert.Equal(t, float32(50), tr.Of[m].Size.Y)
	assert.Equal(t, []geom.Rect{{W: 190, H: 30}, {X: 210, W: 190, H: 30}}, parts(tr.Of[p]), "balanced under the height")

	p = para(6, nil)
	tr = lay(multicol(2, high(50, true), p), 600)
	assert.Equal(t, []geom.Rect{{W: 190, H: 50}, {X: 210, W: 190, H: 20}}, parts(tr.Of[p]),
		"column-fill: auto fills the first column, less a line for the widows")

	p = para(6, nil)
	m = multicol(2, func(st *computed.Computed) { st.ColumnFillAuto = true }, p)
	tr = lay(m, 600)
	assert.Equal(t, geom.Rect{W: 190, H: 60}, tr.Of[p].Rect(), "column-fill: auto without a height is one column")
	assert.Equal(t, float32(60), tr.Of[m].Size.Y)

	p = para(6, nil)
	m = multicol(2, func(st *computed.Computed) { st.MinSize.Height = computed.Px(50) }, p)
	tr = lay(m, 600)
	assert.Equal(t, float32(50), tr.Of[m].Size.Y)
	assert.Equal(t, float32(30), tr.Of[m].Columns.Rows[0].Height, "a min-height leaves the columns balanced")
}

func TestColumnsPastTheCountOverflowAtTheEnd(t *testing.T) {
	for name, edit := range map[string]func(*computed.Computed){
		"height":     func(st *computed.Computed) { st.Size.Height = computed.Px(25) },
		"max-height": func(st *computed.Computed) { st.MaxSize.Height = computed.Px(25) },
		"fill auto": func(st *computed.Computed) {
			st.MaxSize.Height, st.ColumnFillAuto = computed.Px(25), true
		},
	} {
		p := para(7, nil)
		m := multicol(2, edit, p)
		tr := lay(m, 600)
		assert.Equal(t, geom.Rect{W: 400, H: 25}, tr.Of[m].Rect(), name)
		assert.Equal(t,
			[]geom.Rect{{W: 190, H: 25}, {X: 210, W: 190, H: 25}, {X: 420, W: 190, H: 25}, {X: 630, W: 190, H: 10}},
			parts(tr.Of[p]), name)
		assert.Equal(t, float32(820), tr.Of[m].Content.X, name+": the columns are the scrollable overflow")
	}
}

func TestAPositionedBoxInColumns(t *testing.T) {
	badge := el(dom.Div, func(st *computed.Computed) {
		absolute(st)
		st.Inset.Top, st.Inset.Right = computed.Px(3), computed.Px(4)
	})
	static := el(dom.Div, func(st *computed.Computed) {
		absolute(st)
		st.Inset.Top = computed.Length{}
	})
	moved := para(3, func(st *computed.Computed) {
		st.Position, st.Inset.Top, st.Inset.Left = computed.Relative, computed.Px(-5), computed.Px(5)
	})
	m := multicol(2, func(st *computed.Computed) { st.Position = computed.Relative }, badge, para(3, nil), static, moved)
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{X: 386, Y: 3, W: 10, H: 10}, tr.Of[badge].Rect(),
		"the container is its containing block, whole")
	assert.Equal(t, geom.Rect{Y: 30, W: 10, H: 10}, tr.Of[static].Rect(),
		"a box with no inset between blocks stays under the block before it, as Chrome's")
	assert.Equal(t, geom.Rect{X: 215, Y: -5, W: 190, H: 30}, tr.Of[moved].Rect(),
		"position: relative moves it from its column")
}

func TestAFloatStaysWithTheLinesBesideIt(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 50, 25))
	p := para(6, nil)
	m := multicol(2, nil, f, p)
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{W: 50, H: 25}, tr.Of[f].Rect())
	assert.Equal(t, []geom.Rect{{W: 190, H: 30}, {X: 210, W: 190, H: 30}}, parts(tr.Of[p]))
	assert.Equal(t, fragmentAt{"H", 50, 0}, fragments(tr.Of[p])[0], "the lines beside the float start after it")
}

func TestAnEmptyFloatIsCutAsRoomBesideTheLines(t *testing.T) {
	f := el(dom.Div, float(computed.FloatRight, 50, 100))
	p := para(1, nil)
	m := multicol(2, nil, f, p)
	tr := lay(m, 600)
	assert.Equal(t, float32(50), tr.Of[m].Size.Y, "the float's room shared by two")
	assert.Equal(t, []geom.Rect{{X: 140, W: 50, H: 50}, {X: 350, W: 50, H: 50}}, parts(tr.Of[f]))
	assert.Equal(t, geom.Rect{W: 190, H: 10}, tr.Of[p].Rect(), "the line beside it stays in the first column")
}

func TestANestedMultiColumnContainerIsOneBox(t *testing.T) {
	inner := multicol(2, func(st *computed.Computed) { st.Size.Width = computed.Length{} }, para(4, nil))
	a, c := para(2, nil), para(2, nil)
	m := multicol(2, nil, a, inner, c)
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{Y: 20, W: 190, H: 20}, tr.Of[inner].Rect())
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 20}, tr.Of[c].Rect())
	assert.Equal(t, 2, tr.Of[inner].Columns.Rows[0].Count)
}

func TestAMultiColumnContainerShrinksToItsColumns(t *testing.T) {
	a, b := el(dom.P, block, text("HHHH HH")), el(dom.P, block, text("HH"))
	m := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Float = computed.Block, computed.FloatLeft
		st.ColumnCount, st.Gap.Width = 2, computed.Px(20)
	}, a, b)
	tr := lay(el(dom.Div, width(500), m), 600)
	assert.Equal(t, geom.Rect{W: 160, H: 10}, tr.Of[m].Rect(), "two columns as wide as the widest line, and the gap")
	assert.Equal(t, geom.Rect{X: 90, W: 70, H: 10}, tr.Of[b].Rect())
}

func TestARetainedLayoutMovesKeptTextToItsNewColumn(t *testing.T) {
	single := func(st *computed.Computed) { st.Orphans, st.Widows = 1, 1 }
	c, a, b := para(4, nil), para(2, nil), para(2, single)
	m := multicol(2, nil, c, a, b)
	root := el(dom.Div, block, m)
	var keep Retained
	tr := Layout(root, geom.V2(600, 600), ahemFonts{}, Retain(&keep))
	assert.Equal(t, geom.Rect{X: 210, Y: 20, W: 190, H: 20}, tr.Of[b].Rect())
	assert.Equal(t, []fragmentAt{{"H", 0, 0}, {"H", 0, 10}}, fragments(tr.Of[b]))
	c.Remove()
	tr = Layout(root, geom.V2(600, 600), ahemFonts{}, Retain(&keep))
	assert.Equal(t, geom.Rect{W: 190, H: 20}, tr.Of[a].Rect())
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 20}, tr.Of[b].Rect(), "a kept paragraph follows the columns")
	c = para(1, nil)
	m.Append(c)
	tr = Layout(root, geom.V2(600, 600), ahemFonts{}, Retain(&keep))
	assert.Equal(t, []geom.Rect{{Y: 20, W: 190, H: 10}, {X: 210, W: 190, H: 10}}, parts(tr.Of[b]),
		"a kept paragraph is cut where the columns now break")
	assert.Equal(t, []fragmentAt{{"H", 0, 20}, {"H", 210, 0}}, fragments(tr.Of[b]))
}

func TestASpannerHoldsAPositionedBoxWhereItsLineHasIt(t *testing.T) {
	abs := el(dom.Span, func(st *computed.Computed) {
		st.Display, st.Position, st.StaticInline = computed.Block, computed.Absolute, true
		st.Size.Width, st.Size.Height = computed.Px(10), computed.Px(10)
	})
	s := el(dom.Div, func(st *computed.Computed) { st.Display, st.ColumnSpanAll = computed.Block, true },
		el(dom.Span, nil, text("HH"), abs))
	m := multicol(2, func(st *computed.Computed) { st.Position = computed.Relative }, para(4, nil), s, para(2, nil))
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{Y: 20, W: 400, H: 10}, tr.Of[s].Rect(), "across the columns, below the first row")
	assert.Equal(t, float32(20), tr.Of[abs].Rect().X, "after the text before it")
	assert.Equal(t, float32(20), tr.Of[abs].Rect().Y)
}

func TestAFlexRowsItemsAreCutWhereTheColumnEnds(t *testing.T) {
	a, b := para(4, nil), para(2, nil)
	f := el(dom.Div, func(st *computed.Computed) { st.Display = computed.FlexDisplay }, a, b)
	m := multicol(2, nil, f)
	tr := lay(m, 600)
	assert.Equal(t, float32(20), tr.Of[m].Size.Y)
	assert.Equal(t, []geom.Rect{{W: 190, H: 20}, {X: 210, W: 190, H: 20}}, parts(tr.Of[f]))
	assert.Equal(t, []fragmentAt{{"H", 0, 0}, {"H", 0, 10}, {"H", 210, 0}, {"H", 210, 10}}, fragments(tr.Of[a]))
	assert.Len(t, parts(tr.Of[b]), 2, "stretched as tall as the line, cut with it")
}

func TestAForcedBreakCutsABoxThatAvoidsBreaks(t *testing.T) {
	a := para(2, nil)
	b := para(2, func(st *computed.Computed) { st.BreakBefore = computed.BreakColumn })
	avoid := el(dom.Div, func(st *computed.Computed) { st.Display, st.BreakInsideAvoid = computed.Block, true }, a, b)
	m := multicol(2, nil, avoid)
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{X: 210, W: 190, H: 20}, tr.Of[b].Rect())
	assert.Len(t, parts(tr.Of[avoid]), 2)
}

func TestASpannerDeeperDownSpansTheColumns(t *testing.T) {
	s := el(dom.Div, func(st *computed.Computed) { st.Display, st.ColumnSpanAll = computed.Block, true }, text("H"))
	a, b := para(3, nil), para(4, nil)
	w := el(dom.Div, block, a, s, b)
	m := multicol(2, nil, w)
	tr := lay(m, 600)
	assert.Equal(t, geom.Rect{Y: 20, W: 400, H: 10}, tr.Of[s].Rect(), "across the columns, below the first row")
	assert.Equal(t, []geom.Rect{{W: 190, H: 20}, {X: 210, W: 190, H: 10}, {Y: 30, W: 190, H: 20},
		{X: 210, Y: 30, W: 190, H: 20}}, parts(tr.Of[w]), "the block round it shows on either side of it")
	assert.Equal(t, float32(50), tr.Of[m].Size.Y)

	s = el(dom.Div, func(st *computed.Computed) { st.Display, st.ColumnSpanAll = computed.Block, true }, text("H"))
	a, b = para(4, nil), para(4, nil)
	padded := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Padding = computed.Block, computed.Sides[computed.Length]{Top: computed.Px(3), Bottom: computed.Px(5),
			Left: computed.Px(7), Right: computed.Px(7)}
	}, a, s, b)
	tr = lay(multicol(2, nil, padded), 600)
	assert.Equal(t, geom.Rect{Y: 23, W: 400, H: 10}, tr.Of[s].Rect(), "across the columns, not the padding")
	assert.Equal(t, []geom.Rect{{W: 190, H: 23}, {X: 210, W: 190, H: 20}, {Y: 33, W: 190, H: 25},
		{X: 210, Y: 33, W: 190, H: 25}}, parts(tr.Of[padded]), "its top padding above the spanner, its bottom below")
	assert.Equal(t, geom.Rect{X: 7, Y: 3, W: 176, H: 20}, parts(tr.Of[a])[0], "inside the padding")
}

func TestATablesSpacingBelowItsLastRowGivesWayAtTheColumnsEnd(t *testing.T) {
	var rows []*dom.Node
	for range 4 {
		rows = append(rows, el(dom.Tr, nil, el(dom.Td, block, text("H"))))
	}
	table := el(dom.Table, func(st *computed.Computed) { st.BorderSpacing = [2]float32{0, 4} }, el(dom.Tbody, nil,
		rows...))
	m := multicol(2, nil, table)
	tr := lay(m, 600)
	assert.Equal(t, float32(30), tr.Of[m].Size.Y, "two rows a column")
	got := parts(tr.Of[table])
	require.Len(t, got, 2)
	assert.Equal(t, float32(30), got[0].H)
	assert.Equal(t, float32(28), got[1].H, "two rows, the spacing between and below them, which the column has room for")
}

func TestAForcedBreakInABoxSideBySideBreaksItAlone(t *testing.T) {
	after := para(2, func(st *computed.Computed) { st.BreakBefore = computed.BreakColumn })
	a, b := el(dom.Div, block, para(2, nil), after), para(6, nil)
	f := el(dom.Div, func(st *computed.Computed) { st.Display = computed.FlexDisplay }, a, b)
	m := multicol(2, nil, f)
	tr := lay(m, 600)
	assert.Equal(t, float32(60), tr.Of[m].Size.Y, "the first run holds the item without a break whole")
	assert.Equal(t, float32(210), tr.Of[after].Rect().X)
	assert.Equal(t, float32(0), tr.Of[after].Rect().Y)
	bs := parts(tr.Of[b])
	require.Len(t, bs, 2, "stretched to the row in the column the break sends it on to")
	assert.Equal(t, float32(60), bs[0].H)
	assert.Equal(t, float32(20), bs[1].H)

	after = para(2, func(st *computed.Computed) { st.BreakBefore = computed.BreakColumn })
	cell := func(kids ...*dom.Node) *dom.Node { return el(dom.Td, nil, kids...) }
	c := para(6, nil)
	table := el(dom.Table, nil, el(dom.Tr, nil, cell(para(2, nil), after), cell(c)))
	tr = lay(multicol(2, nil, table), 600)
	assert.Equal(t, float32(210), tr.Of[after].Rect().X)
	assert.False(t, tr.Of[c].Broken, "a cell ends with its content")
}

func TestAPositionedBoxBesideTheLinesIsCutByItsOwn(t *testing.T) {
	abs := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Position = computed.Block, computed.Absolute
		st.Inset.Top, st.Inset.Right, st.Size.Width = computed.Px(5), computed.Px(0), computed.Px(50)
	}, para(5, nil))
	cb := el(dom.Div, func(st *computed.Computed) { st.Display, st.Position = computed.Block, computed.Relative },
		para(7, nil), abs)
	tr := lay(multicol(2, nil, cb), 600)
	assert.Equal(t, float32(40), tr.Of[cb].Rect().H, "balanced by the flow alone")
	assert.Equal(t, []geom.Rect{{X: 140, Y: 5, W: 50, H: 35}, {X: 350, W: 50, H: 20}}, parts(tr.Of[abs]))
}
