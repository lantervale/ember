package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// el is an element with a computed style: Initial, 10px Ahem with a line height of 1, then
// edit.
func el(tag dom.Tag, edit func(*computed.Computed), children ...*dom.Node) *dom.Node {
	n := dom.NewElement(tag)
	st := computed.Initial()
	st.Font = computed.Font{Family: []string{"ahem"}, Size: 10, Weight: 400}
	st.LineHeight = computed.LineHeight{Factor: 1}
	agentDisplay(tag, st)
	if edit != nil {
		edit(st)
	}
	dom.Data(n).Style = st
	n.Append(children...)
	for _, c := range n.Children() {
		if d := dom.Data(c); !c.IsText() && d.Style == nil {
			implied := computed.Initial()
			agentDisplay(dom.TagOf(c), implied)
			d.Style = implied
		}
	}
	return n
}

// agentDisplay gives st the display the user agent's sheet gives a table's elements.
func agentDisplay(tag dom.Tag, st *computed.Computed) {
	parts := map[dom.Tag]computed.TablePart{ //nolint:exhaustive // the table's elements alone
		dom.Tr: computed.TableRow, dom.Td: computed.TableCell, dom.Th: computed.TableCell, dom.Tbody: computed.TableRowGroup,
		dom.Thead: computed.TableHeaderGroup, dom.Tfoot: computed.TableFooterGroup, dom.Caption: computed.TableCaption,
		dom.Col: computed.TableColumn, dom.Colgroup: computed.TableColumnGroup,
	}
	if part, ok := parts[tag]; ok {
		st.Display, st.TablePart = computed.Block, part
	}
	if tag == dom.Table {
		st.Display, st.Table = computed.Block, true
	}
}

func text(s string) *dom.Node { return dom.NewText(s) }

func block(st *computed.Computed) { st.Display = computed.Block }

func width(w float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Px(w)
	}
}

func lay(root *dom.Node, w float32) *box.Tree {
	return Layout(root, geom.V2(w, 600), ahemFonts{})
}

func lines(b *box.Box) []string {
	var out []string
	for _, c := range b.Children {
		for _, f := range c.Lines {
			out = append(out, f.Text)
		}
	}
	return out
}

func TestTextWrapsAtSpaces(t *testing.T) {
	p := el(dom.P, width(50), text("HH HH HHH H"))
	tr := lay(el(dom.Div, block, p), 200)
	b := tr.Of[p]
	assert.Equal(t, geom.Vec2{X: 50, Y: 20}, b.Size)
	assert.Equal(t, []string{"HH HH", "HHH H"}, lines(b), "five glyphs a line")
}

func TestCollapsibleSpacesCollapse(t *testing.T) {
	p := el(dom.P, width(200), text("  HH   \n  HH  "))
	tr := lay(el(dom.Div, block, p), 200)
	require.Len(t, tr.Of[p].Children, 1)
	frags := tr.Of[p].Children[0].Lines
	require.Len(t, frags, 1)
	assert.Equal(t, "HH HH", frags[0].Text)
	assert.Equal(t, float32(50), frags[0].Rect.W)
}

func TestNoWrapKeepsOneLine(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) {
		width(30)(st)
		st.WhiteSpace = computed.NoWrapSpace
	}, text("HH HH HH"))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, float32(10), tr.Of[p].Size.Y)
	assert.Equal(t, float32(80), tr.Of[p].Content.X, "the overflowing line is the scrollable width")
}

func TestPreBreaksAtNewlinesOnly(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) {
		width(30)(st)
		st.WhiteSpace = computed.Pre
	}, text("HH  HH\nH"))
	tr := lay(el(dom.Div, block, p), 200)
	frags := tr.Of[p].Children[0].Lines
	require.Len(t, frags, 2)
	assert.Equal(t, "HH  HH", frags[0].Text)
	assert.Equal(t, "H", frags[1].Text)
}

func TestEllipsisCutsTheOverflowingLine(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) {
		width(45)(st)
		st.WhiteSpace = computed.NoWrapSpace
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		st.Ellipsis = true
	}, text("HHHHHHHH"))
	tr := lay(el(dom.Div, block, p), 200)
	frags := tr.Of[p].Children[0].Lines
	require.Len(t, frags, 2)
	assert.Equal(t, "HHH", frags[0].Text, "three glyphs and the ellipsis fit in 45")
	assert.False(t, frags[0].Ellipsis)
	assert.Equal(t, "…", frags[1].Text)
	assert.True(t, frags[1].Ellipsis)
	assert.Equal(t, int32(3), frags[1].Start, "where the text is cut")
	assert.Equal(t, frags[0].Rect.X+frags[0].Rect.W, frags[1].Rect.X)
	assert.LessOrEqual(t, frags[0].Rect.W+frags[1].Rect.W, float32(45))
}

func TestEllipsisStartCutsTheLinesStart(t *testing.T) {
	cut := func(st *computed.Computed) {
		width(45)(st)
		st.WhiteSpace = computed.NoWrapSpace
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		st.Ellipsis, st.EllipsisStart = true, true
	}
	p := el(dom.P, cut, text("ABCDEFGH"))
	tr := lay(el(dom.Div, block, p), 200)
	frags := tr.Of[p].Children[0].Lines
	require.Len(t, frags, 2)
	assert.Equal(t, "…", frags[0].Text)
	assert.True(t, frags[0].Ellipsis)
	assert.Equal(t, "FGH", frags[1].Text, "the ellipsis and the last three glyphs fit in 45")
	assert.Equal(t, int32(5), frags[1].Start, "their place in the text")
	assert.Equal(t, float32(5), tr.Of[p].Children[0].Pos.X+frags[0].Rect.X,
		"flush with the box's end, as Chrome's right-to-left cut, the room left before it")

	span := el(dom.Span, nil, text("WXYZ"))
	q := el(dom.P, cut, text("ABCD"), span)
	tr = lay(el(dom.Div, block, q), 200)
	assert.Empty(t, tr.Of[q].Children[0].Lines, "a run cut away whole")
	lines := tr.Of[span].Children[0].Lines
	require.Len(t, lines, 2)
	assert.Equal(t, "…", lines[0].Text)
	assert.Equal(t, "XYZ", lines[1].Text)
	assert.Equal(t, float32(5), tr.Of[span].Children[0].Rect().X-tr.Of[q].Rect().X+lines[0].Rect.X)

	fits := el(dom.P, cut, text("ABC"))
	tr = lay(el(dom.Div, block, fits), 200)
	assert.Equal(t, "ABC", tr.Of[fits].Children[0].Lines[0].Text, "nothing cut when it fits")
}

func TestTextAlign(t *testing.T) {
	for _, c := range []struct {
		align computed.TextAlign
		x     float32
	}{{computed.Start, 0}, {computed.Center, 15}, {computed.Right, 30}} {
		p := el(dom.P, func(st *computed.Computed) {
			width(50)(st)
			st.TextAlign = c.align
		}, text("HH"))
		tr := lay(el(dom.Div, block, p), 200)
		assert.Equal(t, c.x, tr.Of[p].Children[0].Pos.X, "align %v", c.align)
	}
}

func TestACentredLineStartsOnAWholeLayoutUnit(t *testing.T) {
	const unit = float32(1) / 64

	p := el(dom.P, func(st *computed.Computed) {
		width(50 + 3*unit)(st)
		st.TextAlign = computed.Center
	}, text("HH"))
	tr := lay(el(dom.Div, block, p), 200)

	assert.InDelta(t, 15+unit, tr.Of[p].Children[0].Pos.X, 0, "half of 30 and 3 units, cut to the unit")
}

func TestSpanCoversItsText(t *testing.T) {
	span := el(dom.Span, nil, text("HHH"))
	p := el(dom.P, width(200), text("HH "), span)
	tr := lay(el(dom.Div, block, p), 200)
	b := tr.Of[span]
	require.NotNil(t, b)
	assert.Same(t, tr.Of[p], b.Parent)
	assert.Equal(t, geom.Vec2{X: 30, Y: 0}, b.Pos)
	assert.Equal(t, geom.Vec2{X: 30, Y: 10}, b.Size)
}

func TestAtomicInlineSitsOnTheLine(t *testing.T) {
	button := el(dom.Button, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.Padding = computed.All(computed.Px(4))
		st.Border = computed.All[float32](1)
	}, text("HH"))
	p := el(dom.P, width(200), text("H "), button)
	tr := lay(el(dom.Div, block, p), 200)
	b := tr.Of[button]
	assert.Equal(t, geom.Vec2{X: 30, Y: 20}, b.Size, "20 of text and 10 of padding and border")
	assert.Equal(t, float32(20), b.Pos.X, "after H and a space")
	assert.Equal(t, float32(20), tr.Of[p].Size.Y, "the line box grows to the button")
	assert.Equal(t, float32(0), b.Pos.Y, "the button's text sits on the line's baseline")
	assert.Equal(t, box.Edges{Top: 1, Right: 1, Bottom: 1, Left: 1}, b.Border)
	assert.Equal(t, box.Edges{Top: 4, Right: 4, Bottom: 4, Left: 4}, b.Padding)
	require.Len(t, b.Children, 1)
	assert.Equal(t, geom.Vec2{X: 5, Y: 5}, b.Children[0].Pos, "its text inside its border and padding")
}

func TestAtomicInlinesWrap(t *testing.T) {
	var buttons []*dom.Node
	for range 3 {
		buttons = append(buttons, el(dom.Button, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.Size.Width = computed.Px(40)
		}, text("H")))
	}
	p := el(dom.P, width(100), buttons[0], buttons[1], buttons[2])
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, geom.Vec2{X: 40, Y: 0}, tr.Of[buttons[1]].Pos)
	assert.Equal(t, geom.Vec2{X: 0, Y: 10}, tr.Of[buttons[2]].Pos)
}

func TestTextBesideBlocksGetsAnAnonymousBlock(t *testing.T) {
	inner := el(dom.Div, block, text("HH"))
	root := el(dom.Div, block, text("H"), inner)
	tr := lay(root, 200)
	b := tr.Of[root]
	require.Len(t, b.Children, 2)
	assert.Equal(t, box.AnonymousBlock, b.Children[0].Kind)
	assert.Equal(t, box.TextRun, b.Children[0].Children[0].Kind)
	assert.Equal(t, float32(10), tr.Of[inner].Pos.Y)
}

func TestFlexTextItem(t *testing.T) {
	label := el(dom.Span, nil, text("HHHH"))
	row := el(dom.Div, func(st *computed.Computed) { st.Display = computed.FlexDisplay }, label)
	tr := lay(row, 200)
	assert.Equal(t, geom.Vec2{X: 40, Y: 10}, tr.Of[label].Size, "an inline child of a flex container is blockified")
}

func TestTextBreaksAfterHyphens(t *testing.T) {
	p := el(dom.P, width(40), text("aa-bb-cc"))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, []string{"aa-", "bb-", "cc"}, lines(tr.Of[p]))
}

func TestBreaksAcrossRuns(t *testing.T) {
	s := el(dom.Span, nil, text("-bb"))
	p := el(dom.P, width(30), text("aa"), s)
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, []string{"aa"}, lines(tr.Of[p]))
	assert.Equal(t, float32(20), tr.Of[p].Size.Y, "aa-, then bb: the break after the span's hyphen")
}

func TestNoWrapKeepsHyphenatedWordsWhole(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) { width(40)(st); st.WhiteSpace = computed.NoWrapSpace }, text("aa-bb-cc"))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, []string{"aa-bb-cc"}, lines(tr.Of[p]))
}

func TestSpanEdgesTakeRoom(t *testing.T) {
	s := el(dom.Span, func(st *computed.Computed) {
		st.Padding = computed.Sides[computed.Length]{Top: computed.Px(2), Right: computed.Px(5), Bottom: computed.Px(2),
			Left: computed.Px(5)}
		st.Margin.Left = computed.Px(3)
		st.Border = computed.Sides[float32]{Left: 1, Right: 1}
		st.BorderStyle = computed.All(computed.BorderSolid)
	}, text("HH"))
	p := el(dom.P, width(200), text("H"), s, text("H"))
	tr := lay(el(dom.Div, block, p), 200)
	sb := tr.Of[s].Rect()
	assert.Equal(t, geom.Rect{X: 13, Y: -2, W: 32, H: 14}, sb,
		"border box: after H and the margin, 1+5+20+5+1 wide, content area plus vertical padding")
	last := tr.Of[p].Children[2]
	assert.Equal(t, float32(45), last.Rect().X, "10 + 3 + 32: no right margin")
}

func TestNestedSpansAreInTheTree(t *testing.T) {
	inner := el(dom.Span, nil, text("b"))
	outer := el(dom.Span, nil, text("a"), inner)
	empty := el(dom.Span, nil)
	p := el(dom.P, width(200), outer, empty, text("c"))
	tr := lay(el(dom.Div, block, p), 200)
	require.NotNil(t, tr.Of[inner])
	assert.Same(t, tr.Of[outer], tr.Of[inner].Parent)
	assert.Same(t, tr.Of[p], tr.Of[outer].Parent)
	assert.Same(t, tr.Of[p], tr.Of[empty].Parent, "an empty span is in the tree too")
}

func TestOverflowWrapBreaksLongWords(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) { width(30)(st); st.BreakWord = true }, text("HH HHHHHHHH H"))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, []string{"HH", "HHH", "HHH", "HH", "H"}, lines(tr.Of[p]), "HH H would be 40 wide")
}

func TestOverflowWrapAndMinContent(t *testing.T) {
	word := func(anywhere bool) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.BreakWord = true
			st.BreakAnywhere = anywhere
		}, text("HHHHHH"))
	}
	bw, ba := word(false), word(true)
	tr := lay(el(dom.Div, width(5), bw, ba), 200)
	assert.Equal(t, float32(60), tr.Of[bw].Size.X, "break-word leaves min-content alone")
	assert.Equal(t, float32(10), tr.Of[ba].Size.X, "anywhere: one grapheme")
}

func TestJustify(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) { width(70)(st); st.TextAlign = computed.Justify }, text("H H HH HH H"))
	tr := lay(el(dom.Div, block, p), 200)
	run := tr.Of[p].Children[0]
	var firstLine []float32
	for _, f := range run.Lines {
		if f.Rect.Y == 0 {
			firstLine = append(firstLine, f.Rect.X)
		}
	}
	assert.Equal(t, []float32{0, 25, 50}, firstLine, "H H HH is 60 wide in 70: 5 more a space, words placed one by one")
	last := run.Lines[len(run.Lines)-1]
	assert.Equal(t, "HH H", last.Text, "the last line isn't justified")
}

func TestAtomsInsideSpansAreTheirChildren(t *testing.T) {
	atom := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.Size = computed.Size[computed.Length]{Width: computed.Px(20), Height: computed.Px(10)}
	})
	s := el(dom.Span, func(st *computed.Computed) { st.Padding.Left = computed.Px(5) }, text("H"), atom)
	p := el(dom.P, width(200), text("HH"), s)
	tr := lay(el(dom.Div, block, p), 200)
	assert.Same(t, tr.Of[s], tr.Of[atom].Parent)
	assert.Equal(t, float32(20+5+10), tr.Of[atom].Rect().X, "after HH, the span's padding and its H")
}

func TestAtomSizingKeywords(t *testing.T) {
	atom := func(w computed.Length) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.Size.Width = w
		}, text("HH HHH H"))
	}
	minC := atom(computed.Length{Kind: computed.MinContent})
	maxC := atom(computed.Length{Kind: computed.MaxContent})
	fit := atom(computed.Length{Kind: computed.FitContent, Px: 45})
	tr := lay(el(dom.Div, width(50), minC, maxC, fit), 200)
	assert.Equal(t, float32(30), tr.Of[minC].Size.X, "min-content: the widest word")
	assert.Equal(t, float32(80), tr.Of[maxC].Size.X, "max-content: one line, wider than the 50 it sits in")
	assert.Equal(t, float32(45), tr.Of[fit].Size.X, "fit-content(45px): min(80, max(30, 45))")
}

func TestSpanEdgesAndFragments(t *testing.T) {
	s := el(dom.Span, func(st *computed.Computed) {
		st.Padding = computed.Sides[computed.Length]{Top: computed.Px(1), Right: computed.Px(2), Bottom: computed.Px(1),
			Left: computed.Px(2)}
		st.Border = computed.Sides[float32]{Top: 1, Right: 1, Bottom: 1, Left: 1}
		st.BorderStyle = computed.All(computed.BorderSolid)
	}, text("HHH HHH"))
	p := el(dom.P, width(60), text("HH "), s)
	tr := lay(el(dom.Div, block, p), 200)
	b := tr.Of[s]
	assert.Equal(t, box.Edges{Top: 1, Right: 1, Bottom: 1, Left: 1}, b.Border)
	assert.Equal(t, box.Edges{Top: 1, Right: 2, Bottom: 1, Left: 2}, b.Padding)
	require.Len(t, b.Fragments, 2, "HH |HHH, then HHH| on the next line")
	first, last := b.Fragments[0], b.Fragments[1]
	assert.Equal(t, float32(3+30), first.W, "left edge and HHH")
	assert.Equal(t, float32(30+3), last.W, "HHH and right edge")
	assert.Equal(t, float32(0), last.X, "the second line starts at the line's start")
	assert.Equal(t, float32(10), last.Y-first.Y, "one line apart")
}

func TestSummaryMarker(t *testing.T) {
	sum := el(dom.Summary,
		func(st *computed.Computed) {
			block(st)
			st.ListItem = true
			st.ListStyle = computed.ListDisclosureClosed
		}, text("HH"))
	plain := el(dom.Summary,
		func(st *computed.Computed) { block(st); st.ListItem = true; st.ListStyle = computed.ListNone }, text("HH"))
	asBlock := el(dom.Summary,
		func(st *computed.Computed) { block(st); st.ListStyle = computed.ListDisclosureClosed }, text("HH"))
	tr := lay(el(dom.Div, block, el(dom.Details, block, sum),
		el(dom.Details, block, plain), el(dom.Details, block, asBlock)), 200)
	b := tr.Of[sum]
	require.NotEmpty(t, b.Children)
	m := b.Children[0]
	assert.Equal(t, box.Marker, m.Kind)
	assert.Same(t, sum, m.Node)
	w := float32(2 * 10)
	assert.InDelta(t, w, m.Size.X, 0.01, "▸ and a space, as Chrome's ::marker text")
	assert.InDelta(t, w, b.Children[1].Pos.X, 0.01, "the text after the marker")
	require.Len(t, m.Lines, 1)
	assert.Equal(t, "▸", m.Lines[0].Text)
	assert.Equal(t, b.Children[1].Pos.Y+b.Children[1].Lines[0].Baseline,
		m.Pos.Y+m.Lines[0].Baseline, "on the text's baseline")
	for _, c := range tr.Of[plain].Children {
		assert.NotEqual(t, box.Marker, c.Kind, "list-style: none has no marker")
	}
	for _, c := range tr.Of[asBlock].Children {
		assert.NotEqual(t, box.Marker, c.Kind, "a display: block summary has no marker, as in Chrome")
	}
}

func TestAnOpenSummarysMarkerIsTheDownTriangle(t *testing.T) {
	sum := el(dom.Summary,
		func(st *computed.Computed) { block(st); st.ListItem = true; st.ListStyle = computed.ListDisclosureOpen }, text("HH"))
	m := lay(el(dom.Div, block, el(dom.Details, block, sum)), 200).Of[sum].Children[0]
	require.Len(t, m.Lines, 1)
	assert.Equal(t, "▾", m.Lines[0].Text)
}

// laidNodes lays root out as Layout does and returns its nodes by their element.
func laidNodes(root *dom.Node, w float32) map[*dom.Node]*node {
	t := &tree{fonts: ahemFonts{}, out: &box.Tree{Of: map[*dom.Node]*box.Box{}}}
	r := t.build(root, nil)
	t.root(r, spaces{def(w), def(600)})
	t.keepLayout(r)
	out := map[*dom.Node]*node{}
	var walk func(n *node)
	walk = func(n *node) {
		if n.box != nil && n.box.Node != nil {
			out[n.box.Node] = n
		}
		for _, k := range n.kids {
			walk(k)
		}
	}
	walk(r)
	return out
}

func TestOutOfFlowInsideASpanIsAnchoredInItsLine(t *testing.T) {
	abs := el(dom.Span, func(st *computed.Computed) {
		st.Display, st.StaticInline = computed.Block, true
		st.Position = computed.Absolute
		st.Size = computed.Size[computed.Length]{Width: computed.Px(5), Height: computed.Px(5)}
	})
	s := el(dom.Span, func(st *computed.Computed) {
		st.Position = computed.Relative
		st.Padding.Left = computed.Px(2)
	}, text("HH"), abs, text("H"))
	plain := el(dom.Span, func(st *computed.Computed) {
		st.Display, st.StaticInline = computed.Block, true
		st.Position = computed.Absolute
	})
	still := el(dom.Span, nil, text("H"), plain)
	p := el(dom.P, width(200), text("HHH "), s, still)
	nodes := laidNodes(el(dom.Div, block, p), 200)
	c := nodes[p].inline
	o := c.oofOf(nodes[abs])
	if !assert.NotNil(t, o, "the element is the owner's kid, anchored in the text") {
		return
	}
	assert.Equal(t, point{40 + 2 + 20, 0}, o.static, "after HHH, the space, the span's padding and HH")
	assert.True(t, o.positioned, "its span is positioned")
	assert.Equal(t, point{40, 0}, o.areaAt, "the span's padding box")
	assert.Equal(t, size{2 + 30, 10}, o.areaSize)
	q := c.oofOf(nodes[plain])
	if assert.NotNil(t, q) {
		assert.False(t, q.positioned, "a static span leaves the containing block to the owner's")
		assert.Equal(t, point{40 + 2 + 30 + 10, 0}, q.static)
	}
}

func TestAPercentageInAnAnonymousBlockIsOfTheBoxRoundIt(t *testing.T) {
	half := el(dom.Span, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.Size = computed.Size[computed.Length]{Width: computed.Px(10), Height: computed.Percent(50)}
	})
	div := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Px(200)
	}, text("H "), half, el(dom.P, block, text("H")))
	tr := lay(el(dom.Div, width(200), div), 200)
	assert.Equal(t, float32(100), tr.Of[half].Rect().H, "half the div's 200 points, not the line's")
}

func TestAnInlineTextareaKeepsItsOverflow(t *testing.T) {
	content := make(map[computed.Display]geom.Vec2, 2)
	for _, d := range []computed.Display{computed.Block, computed.InlineBlock} {
		ta, _ := control(dom.Textarea, "HHHHHHHHHH HHHHHHHHHH HHHHHHHHHH", func(st *computed.Computed) {
			st.Display = d
			st.Size.Width = computed.Px(150)
			st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		})
		content[d] = lay(el(dom.Div, block, ta), 400).Of[ta].Content
	}
	assert.NotZero(t, content[computed.InlineBlock])
	assert.Equal(t, content[computed.Block], content[computed.InlineBlock], "inline, its scrollable overflow is a block's")
}

func TestTextUnderDisplayNoneHasNoBoxes(t *testing.T) {
	span := el(dom.Span, nil, text("HH"))
	nested := el(dom.Span, nil, text("HH"))
	hidden := el(dom.Div, func(st *computed.Computed) { st.Display = computed.DisplayNone }, span, el(dom.P, block,
		nested))
	tr := lay(el(dom.Div, block, hidden), 200)
	for _, n := range []*dom.Node{span, nested} {
		assert.Nil(t, tr.Of[n], "a span under display: none")
	}
}

func transform(tt computed.TextTransform) func(*computed.Computed) {
	return func(st *computed.Computed) { block(st); st.TextTransform = tt }
}

func TestTextTransformShowsCasedText(t *testing.T) {
	up := el(dom.P, transform(computed.TextTransform{Case: computed.Uppercase}), text("straße"))
	tr := lay(el(dom.Div, block, up), 400)
	frag := tr.Of[up].Children[0].Lines[0]
	assert.Equal(t, "STRASSE", frag.Text, "ß becomes SS")
	assert.Equal(t, float32(70), frag.Rect.W, "measured as shown")
	assert.Equal(t, "straße", up.Children()[0].Text(), "the node keeps its text")

	low := el(dom.P, transform(computed.TextTransform{Case: computed.Lowercase}), text("ÉCOLE"))
	tr = lay(el(dom.Div, block, low), 400)
	assert.Equal(t, "école", tr.Of[low].Children[0].Lines[0].Text)

	capitalize := func(st *computed.Computed) { st.TextTransform = computed.TextTransform{Case: computed.Capitalize} }
	span := el(dom.Span, capitalize, text("lo wörld"))
	capd := el(dom.P, transform(computed.TextTransform{Case: computed.Capitalize}), text("(hel"), span,
		text(" o'neil 3rd-rate"))
	tr = lay(el(dom.Div, block, capd), 400)
	var got string
	for _, b := range []*box.Box{tr.Of[capd].Children[0], tr.Of[span].Children[0], tr.Of[capd].Children[2]} {
		got += b.Lines[0].Text
	}
	assert.Equal(t, "(Hello Wörld O'neil 3rd-Rate", got,
		"each word's first letter as Chrome splits words: past punctuation and hyphens, not apostrophes or digits")
}

func TestAnEditableFieldShowsItsTextAsTyped(t *testing.T) {
	upper := func(st *computed.Computed) { st.TextTransform = computed.TextTransform{Case: computed.Uppercase} }
	in, _ := control(dom.Input, "straße", upper)
	tr := lay(el(dom.Div, block, in), 400)
	assert.Equal(t, "straße", tr.Of[in].Children[0].Lines[0].Text, "edit fields stay untransformed for now")
}

func TestALineEndsAtASpaceBeforeTextThatDoesNotWrap(t *testing.T) {
	nowrap := func(st *computed.Computed) { st.WhiteSpace = computed.NoWrapSpace }
	item := func(s string) *dom.Node {
		return el(dom.Span, nil, el(dom.A, nowrap, text(s)), el(dom.Span, nil, text(" - ")))
	}
	p := el(dom.P, width(120), item("HHH HHH"), item("HH HHHH"), text("\n"), item("HHH HH"))
	tr := lay(p, 120)
	var got []string
	var walk func(b *box.Box, y float32)
	walk = func(b *box.Box, y float32) {
		for _, f := range b.Lines {
			got = append(got, fmt.Sprintf("%s@%g", f.Text, y+f.Rect.Y))
		}
		for _, c := range b.Children {
			walk(c, y+c.Pos.Y)
		}
	}
	walk(tr.Of[p], 0)
	assert.Equal(t, []string{"HHH HHH@0", " -@0", "HH HHHH@10", " -@10", "HHH HH@20", " -@20"}, got,
		"the space that ends a separator is a place to break, though the link after it does not wrap")
}

func TestHalfTheLeadingAboveTheGlyphsIsFlooredInDevicePixels(t *testing.T) {
	st := computed.Initial()
	st.LineHeight = computed.LineHeight{Px: 16.25}
	m := box.Metrics{Ascent: 12.5, Descent: 2.5}
	h, base := LineHeight(m, st, 1)
	assert.InDelta(t, 16.25, h, 1e-6)
	assert.InDelta(t, 12.5, base, 1e-6, "0.625 floors to no point")
	_, base = LineHeight(m, st, 2)
	assert.InDelta(t, 13, base, 1e-6, "1.25 device pixels floor to one")
}

func TestALineHeightIsFlooredToTheLayoutUnit(t *testing.T) {
	st := computed.Initial()
	st.Font.Size = 8
	st.LineHeight = computed.LineHeight{Factor: 1.37}
	h, _ := LineHeight(box.Metrics{Ascent: 8, Descent: 2}, st, 1)
	assert.InDelta(t, 701.0/64, h, 1e-6, "10.96 floors to 701/64")
	st.LineHeight = computed.LineHeight{Px: 10.99}
	h, _ = LineHeight(box.Metrics{Ascent: 8, Descent: 2}, st, 2)
	assert.InDelta(t, 1406.0/128, h, 1e-6, "21.98 device pixels floor to 1406/64")
}

func TestALeadingOfLessThanAUnitBelowNoneTakesNothingAbove(t *testing.T) {
	st := computed.Initial()
	st.LineHeight = computed.LineHeight{Px: 2367.0 / 64}
	_, base := LineHeight(box.Metrics{Ascent: 29, Descent: 8}, st, 1)
	assert.InDelta(t, 29, base, 1e-6, "half of -1/64 truncates to none, as Chrome's LayoutUnit divides")
	st.LineHeight = computed.LineHeight{Px: 36}
	_, base = LineHeight(box.Metrics{Ascent: 29, Descent: 8}, st, 1)
	assert.InDelta(t, 28, base, 1e-6, "half of -1 floors to -1")
}

func TestSubAndSuperShiftByADevicePixelMoreCutToTheLayoutUnit(t *testing.T) {
	assert.InDelta(t, 405.0/64, scriptShift(16, 3, 1), 1e-6, "16/3 + 1 is 6.333, cut to 405/64")
	assert.InDelta(t, 746.0/128, scriptShift(16, 3, 2), 1e-6, "32/3 + 1 device pixels, cut to 746/64 of them")
	assert.InDelta(t, 473.0/128, scriptShift(16, 5, 2), 1e-6, "7.4 device pixels")
}

func TestTheSpansOnALineAreThoseReachingItInOrder(t *testing.T) {
	inner := el(dom.Span, nil, text("HH HH"))
	outer := el(dom.Span, nil, text("H "), inner, text(" HHHH"))
	root := el(dom.P, block, text("HHHHH "), outer, text(" "), el(dom.Span, nil, text("HHH HHHH")), text(" HH"))
	kept := Retained{}
	Layout(root, geom.V2(80, 600), ahemFonts{}, Retain(&kept))
	c := kept.nodes[root].inline
	require.NotNil(t, c)
	ls := c.lines(80)
	require.Greater(t, len(ls), 2, "the text wraps over several lines at 80 px")

	c.parts.reset(len(c.spans))
	for _, l := range ls {
		var want []int
		for k, sp := range c.spans {
			if sp.open <= l.to-1 && sp.close >= l.from {
				want = append(want, k)
			}
		}
		got := slices.Clone(c.spansOn(l.from, l.to-1))
		assert.Equal(t, want, got, "line %d..%d", l.from, l.to)
	}
}

func TestACutOpensAndClosesTheSpansAsAWalkOfEveryOneDoes(t *testing.T) {
	empty := el(dom.Span, nil)
	inner := el(dom.Span, nil, text("HH"))
	outer := el(dom.Span, nil, inner, text(" H"))
	twin := el(dom.Span, nil, el(dom.Span, nil, text("HHH")))
	root := el(dom.P, block, text("H "), outer, empty, text(" "), twin, el(dom.Span, nil), text(" H"), el(dom.Span, nil))
	kept := Retained{}
	Layout(root, geom.V2(500, 600), ahemFonts{}, Retain(&kept))
	c := kept.nodes[root].inline
	require.NotNil(t, c)
	require.Len(t, c.spans, 7)

	type edgePiece struct {
		run, span int
		start     bool
	}
	var got []edgePiece
	for _, p := range c.pieces {
		if p.kind == edge {
			got = append(got, edgePiece{p.run, p.span, p.start})
		}
	}
	var want []edgePiece
	open := func(i int) {
		run := min(i, len(c.runs)-1)
		for k := len(c.spans) - 1; k >= 0; k-- {
			if s := c.spans[k]; s.first == i {
				want = append(want, edgePiece{run, k, true})
				if s.end == i {
					want = append(want, edgePiece{run, k, false})
				}
			}
		}
	}
	for i := range c.runs {
		open(i)
		for k, s := range c.spans {
			if s.end == i+1 && s.first <= i {
				want = append(want, edgePiece{i, k, false})
			}
		}
	}
	open(len(c.runs))
	assert.Equal(t, want, got, "the edges stand as a walk of every span at each run puts them")
	assert.Len(t, got, 14, "two edges a span")
}

func TestTheRunOfABytePositionIsTheLastStartingAtOrBeforeIt(t *testing.T) {
	starts := []int{0, 0, 5, 12, 12, 20}
	linear := func(pos int) int {
		k := 0
		for k+1 < len(starts) && starts[k+1] <= pos {
			k++
		}
		return k
	}
	for pos := range 25 {
		assert.Equal(t, linear(pos), runOf(starts, pos), "byte %d", pos)
	}
	assert.Equal(t, 0, runOf([]int{0}, 3))
}

func TestACutGrowsItsPiecesOnce(t *testing.T) {
	root := el(dom.P, block, text("HH HH HH "), el(dom.Span, nil, text("H H")), text(" HHH"))
	kept := Retained{}
	Layout(root, geom.V2(500, 600), ahemFonts{}, Retain(&kept))
	c := kept.nodes[root].inline
	require.NotNil(t, c)

	assert.GreaterOrEqual(t, c.piecesAbout(), len(c.pieces), "the estimate holds every piece cut")
	assert.Less(t, c.piecesAbout(), 2*len(c.pieces), "without doubling the room")
}
