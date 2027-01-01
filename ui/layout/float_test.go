package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

func float(side computed.Float, w, h float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display, st.Float = computed.Block, side
		st.Size.Width, st.Size.Height = computed.Px(w), computed.Px(h)
	}
}

// fragmentAt is a line fragment and where it starts in the border box asked about.
type fragmentAt struct {
	text string
	x, y float32
}

func fragments(b *box.Box) []fragmentAt {
	var out []fragmentAt
	var walk func(b *box.Box, at geom.Vec2)
	walk = func(b *box.Box, at geom.Vec2) {
		for _, f := range b.Lines {
			out = append(out, fragmentAt{f.Text, at.X + f.Rect.X, at.Y + f.Rect.Y})
		}
		for _, c := range b.Children {
			walk(c, at.Add(c.Pos))
		}
	}
	walk(b, geom.Vec2{})
	return out
}

func TestABoxBesideFloatsFitsAllTheWayDown(t *testing.T) {
	bfc := func() *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display, st.Overflow = computed.Block, computed.Size[computed.Overflow]{Width: computed.Hidden,
				Height: computed.Hidden}
			st.Size.Width, st.Size.Height = computed.Px(200), computed.Px(50)
		})
	}
	first, second := bfc(), bfc()
	root := el(dom.Div, width(400), el(dom.Div, float(computed.FloatLeft, 150, 75)),
		el(dom.Div, float(computed.FloatRight, 300, 75)), first, second)
	tr := lay(root, 600)
	assert.Equal(t, geom.V2(150, 0), at(tr.Of[first]), "beside the left float, above the right one below it")
	assert.Equal(t, geom.V2(0, 150), at(tr.Of[second]), "the right float would overlap its bottom: below both")
}

func TestABoxThatShrinksHoldsAFloatAndTheTextBesideIt(t *testing.T) {
	shrunk := func(kids ...*dom.Node) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) { st.Display, st.Float = computed.Block, computed.FloatLeft }, kids...)
	}
	beside := shrunk(el(dom.Div, float(computed.FloatLeft, 50, 10)), el(dom.Div, float(computed.FloatRight, 30, 10)),
		text("HH"))
	above := shrunk(el(dom.Div, float(computed.FloatLeft, 50, 10)), el(dom.Div, block, text("HH")))
	tr := lay(el(dom.Div, width(300), beside, el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Clear = computed.Block, computed.ClearBoth
	}), above), 400)
	assert.Equal(t, float32(50+30+20), tr.Of[beside].Size.X, "side by side on its line")
	assert.Equal(t, float32(50), tr.Of[above].Size.X, "a block of its own goes beside the floats, not past them")
}

func TestLinesGoRoundAFloatAndBelowIt(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 20, 15))
	p := el(dom.P, block, text("HH HH HHHH HHHH"))
	tr := lay(el(dom.Div, width(50), f, p), 200)
	assert.Equal(t, geom.Rect{W: 20, H: 15}, tr.Of[f].Rect())
	assert.Equal(t, geom.Rect{W: 50, H: 40}, tr.Of[p].Rect(), "the paragraph keeps its width, behind the float")
	assert.Equal(t, []fragmentAt{{"HH", 20, 0}, {"HH", 20, 10}, {"HHHH", 0, 20}, {"HHHH", 0, 30}}, fragments(tr.Of[p]),
		"two lines beside the float, the rest under it")
}

func TestAWordTooWideBesideAFloatGoesBelowIt(t *testing.T) {
	f := el(dom.Div, float(computed.FloatRight, 30, 15))
	p := el(dom.P, block, text("HHHH H"))
	tr := lay(el(dom.Div, width(50), f, p), 200)
	assert.Equal(t, geom.Rect{X: 20, W: 30, H: 15}, tr.Of[f].Rect())
	assert.Equal(t, []fragmentAt{{"HHHH", 0, 15}, {"H", 0, 25}}, fragments(tr.Of[p]), "below the float, at the left edge")
	assert.Equal(t, float32(35), tr.Of[p].Size.Y)
}

func TestAFloatAmongTextStandsOnTheLineItFallsOn(t *testing.T) {
	f := el(dom.Span, float(computed.FloatRight, 20, 10))
	p := el(dom.P, block, text("HH "), f, text("HH HH HH"))
	tr := lay(el(dom.Div, width(60), p), 200)
	assert.Equal(t, geom.Rect{X: 40, W: 20, H: 10}, tr.Of[f].Rect())
	assert.Equal(t, []fragmentAt{{"HH", 0, 0}, {"HH HH", 0, 10}, {"HH", 0, 20}}, fragments(tr.Of[p]),
		"its line narrows round it, the text after it going on below")
}

func TestAFloatAmongTextGoesBelowTheLineItDoesNotFitOn(t *testing.T) {
	f := el(dom.Span, float(computed.FloatRight, 20, 10))
	p := el(dom.P, block, text("HH HH "), f, text("HH HH"))
	tr := lay(el(dom.Div, width(60), p), 200)
	assert.Equal(t, geom.Rect{X: 40, Y: 10, W: 20, H: 10}, tr.Of[f].Rect())
	assert.Equal(t, []fragmentAt{{"HH HH", 0, 0}, {"HH", 0, 10}, {"HH", 0, 20}}, fragments(tr.Of[p]),
		"the line keeps its room, and the lines after go round the float")
}

func TestFloatsAmongTextAfterOneThatDoesNotFitGoBelowItsLineToo(t *testing.T) {
	wide := el(dom.Span, float(computed.FloatLeft, 40, 10))
	narrow := el(dom.Span, float(computed.FloatRight, 10, 10))
	p := el(dom.P, block, text("HH HH "), wide, narrow, text("HH"))
	tr := lay(el(dom.Div, width(60), p), 200)
	assert.Equal(t, geom.Rect{Y: 10, W: 40, H: 10}, tr.Of[wide].Rect())
	assert.Equal(t, geom.Rect{X: 50, Y: 10, W: 10, H: 10}, tr.Of[narrow].Rect())
}

func TestClearPutsABlockBelowTheFloatsOfItsSide(t *testing.T) {
	l := el(dom.Div, float(computed.FloatLeft, 10, 30))
	r := el(dom.Div, float(computed.FloatRight, 10, 50))
	clears := func(c computed.Clear) func(*computed.Computed) {
		return func(st *computed.Computed) { st.Display, st.Clear = computed.Block, c }
	}
	a := el(dom.P, clears(computed.ClearLeft), text("H"))
	b := el(dom.P, clears(computed.ClearBoth), text("H"))
	tr := lay(el(dom.Div, width(60), l, r, a, b), 200)
	assert.Equal(t, float32(30), tr.Of[a].Pos.Y)
	assert.Equal(t, float32(50), tr.Of[b].Pos.Y)
}

func TestOnlyAFormattingContextRootGrowsRoundItsFloats(t *testing.T) {
	plain := el(dom.Div, block, el(dom.Div, float(computed.FloatLeft, 10, 30)))
	root := el(dom.Div, func(st *computed.Computed) { st.Display, st.FlowRoot = computed.Block, true },
		el(dom.Div, float(computed.FloatLeft, 10, 30)))
	after := el(dom.Div, block, text("H"))
	tr := lay(el(dom.Div, width(60), plain, root, after), 200)
	assert.Equal(t, float32(0), tr.Of[plain].Size.Y, "a plain block is as tall as its flow")
	assert.Equal(t, geom.Rect{X: 10, W: 50, H: 30}, tr.Of[root].Rect(), "flow-root holds its float, beside the one before")
	assert.Equal(t, float32(30), tr.Of[after].Pos.Y)
}

func TestTextIndentMovesTheFirstLineOnly(t *testing.T) {
	indent := func(l computed.Length) func(*computed.Computed) {
		return func(st *computed.Computed) { st.Display, st.TextIndent = computed.Block, l }
	}
	first := func(l computed.Length, s string) (float32, []string) {
		p := el(dom.P, indent(l), text(s))
		tr := lay(el(dom.Div, width(50), p), 200)
		return fragments(tr.Of[p])[0].x, lines(tr.Of[p])
	}
	x, ls := first(computed.Px(20), "HH HH HH HH")
	assert.Equal(t, float32(20), x)
	assert.Equal(t, []string{"HH", "HH HH", "HH"}, ls, "the first line has 30 points left")
	x, _ = first(computed.Percent(20), "HH")
	assert.Equal(t, float32(10), x, "a percentage is of the block's width")
	x, ls = first(computed.Px(-20), "HH HH HH HH")
	assert.Equal(t, float32(-20), x, "a negative indent hangs the line out")
	assert.Equal(t, []string{"HH HH", "HH HH"}, ls)
	_, ls = first(computed.Px(-30), "HH HH HH HH")
	assert.Equal(t, []string{"HH HH HH", "HH"}, ls, "and gives it more room")
}

func TestTextIndentCountsInShrinkToFitWidths(t *testing.T) {
	s := el(dom.Span,
		func(st *computed.Computed) { st.Display, st.TextIndent = computed.InlineBlock, computed.Px(15) }, text("HHH"))
	tr := lay(el(dom.Div, width(100), s), 200)
	assert.Equal(t, float32(45), tr.Of[s].Size.X)
}

func TestTextIndentCountsBeforeAnAtomicAtItsNarrowest(t *testing.T) {
	floated := func(indent float32, kids ...*dom.Node) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display, st.Float, st.TextIndent = computed.Block, computed.FloatLeft, computed.Px(indent)
		}, kids...)
	}
	square := func(w float32) *dom.Node {
		return el(dom.Span, func(st *computed.Computed) {
			st.Display, st.Size.Width, st.Size.Height = computed.InlineBlock, computed.Px(w), computed.Px(10)
		})
	}
	alone, first, later, out := floated(30, square(10)), floated(30, square(10), text("\u200b"), square(20)),
		floated(30, square(10), el(dom.Br, nil), square(20)), floated(-30, square(50), text("\u200b"), square(10))
	tr := lay(el(dom.Div, width(1), alone, first, later, out), 200)
	assert.Equal(t, float32(40), tr.Of[alone].Size.X, "the indent and the square")
	assert.Equal(t, float32(40), tr.Of[first].Size.X, "the first square past the indent, wider than the second")
	assert.Equal(t, float32(40), tr.Of[later].Size.X, "the second line is not indented")
	assert.Equal(t, float32(20), tr.Of[out].Size.X, "a negative indent takes the first square back")
}

func TestTextAfterABlockIsNotIndentedAgain(t *testing.T) {
	d := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.TextIndent, st.Size.Width = computed.Block, computed.Px(10), computed.Px(100)
	}, text("HH"),
		el(dom.P, func(st *computed.Computed) { st.Display, st.TextIndent = computed.Block, computed.Px(10) }, text("HH")),
		text("HH"))
	tr := lay(el(dom.Div, block, d), 200)
	var xs []float32
	for _, f := range fragments(tr.Of[d]) {
		xs = append(xs, f.x)
	}
	assert.Equal(t, []float32{10, 10, 0}, xs, "the div's first line, the paragraph's, then no indent")
}

func TestAKeptLayoutWithFloatsMatchesAFreshOne(t *testing.T) {
	build := func() (*dom.Node, *dom.Node, *dom.Node) {
		f := el(dom.Div, float(computed.FloatLeft, 20, 25))
		p := el(dom.P, block, text("HH HH HHHH HHHH"))
		after := el(dom.P, block, text("HHH HHH HHH"))
		return el(dom.Div, block, el(dom.Div, width(60), f, p, after)), f, p
	}
	changes := map[string]func(f, p *dom.Node){
		"nothing": func(*dom.Node, *dom.Node) {},
		"the float grows": func(f, _ *dom.Node) {
			restyle(f,
				func(st *computed.Computed) { st.Size.Height = computed.Px(60) })
		},
		"the float moves": func(f, _ *dom.Node) {
			restyle(f,
				func(st *computed.Computed) { st.Float = computed.FloatRight })
		},
		"the float stops floating": func(f, _ *dom.Node) {
			restyle(f, func(st *computed.Computed) { st.Float = computed.FloatNone })
		},
		"the float leaves": func(f, _ *dom.Node) { f.Remove() },
		"the text changes": func(_, p *dom.Node) { p.Children()[0].SetText("H H H H H H H H H H") },
		"a float in the text": func(_, p *dom.Node) {
			p.Append(el(dom.Span, float(computed.FloatRight, 10, 40)),
				text(" HH"))
		},
		"the paragraph clears": func(_, p *dom.Node) {
			restyle(p, func(st *computed.Computed) { st.Clear = computed.ClearBoth })
		},
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			root, f, p := build()
			var r Retained
			layKept(&r, root, 300)
			change(f, p)
			kept := boxes(layKept(&r, root, 300))
			assert.Equal(t, boxes(lay(root, 300)), kept)
			kept = boxes(layKept(&r, root, 300))
			assert.Equal(t, boxes(lay(root, 300)), kept, "and a frame later")
		})
	}
}

func TestABlockAmongFloatsKeepsItsLayoutWhileTheFloatsItSeesStay(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 20, 25))
	beside := el(dom.P, block, text("HH HH HHHH HHHH"))
	below := el(dom.P, block, text("HHH HHH HHH"))
	last := el(dom.P, block, text("H"))
	root := el(dom.Div, block, el(dom.Div, width(60), f, beside, below, last))
	var r Retained
	layKept(&r, root, 300)

	last.Children()[0].SetText("HH HH")
	kept := boxes(layKept(&r, root, 300))

	assert.Equal(t, boxes(lay(root, 300)), kept)
	assert.NotEqual(t, r.gen, r.nodes[beside].performed, "a change below keeps the paragraph beside the float")
	assert.NotEqual(t, r.gen, r.nodes[below].performed, "and the one below it")

	restyle(f, func(st *computed.Computed) { st.Size.Height = computed.Px(60) })
	kept = boxes(layKept(&r, root, 300))

	assert.Equal(t, boxes(lay(root, 300)), kept)
	assert.Equal(t, r.gen, r.nodes[beside].performed, "a float that grew lays out what stands beside it again")
	assert.Equal(t, r.gen, r.nodes[below].performed, "and what it now reaches")
}

func TestABlockThatPlacesAFloatIsNotKeptAmongFloats(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 20, 25))
	placing := el(dom.P, block, el(dom.Span, float(computed.FloatRight, 10, 40)), text("HH HH"))
	last := el(dom.P, block, text("H"))
	root := el(dom.Div, block, el(dom.Div, width(60), f, placing, last))
	var r Retained
	layKept(&r, root, 300)

	last.Children()[0].SetText("HH HH")
	kept := boxes(layKept(&r, root, 300))

	assert.Equal(t, boxes(lay(root, 300)), kept)
	assert.Equal(t, r.gen, r.nodes[placing].performed, "a block placing a float of its own lays out again")
}

func clearing(c computed.Clear) func(*computed.Computed) {
	return func(st *computed.Computed) { st.Clear = c }
}

func TestABreakThatClearsStartsTheNextLineBelowTheFloats(t *testing.T) {
	p := el(dom.P, block, el(dom.Div, float(computed.FloatLeft, 10, 30)), text("H"),
		el(dom.Br, clearing(computed.ClearBoth)), text("H"))
	tr := lay(el(dom.Div, width(60), p), 200)
	assert.Equal(t, []fragmentAt{{"H", 10, 0}, {"H", 0, 30}}, fragments(tr.Of[p]))
	assert.Equal(t, float32(40), tr.Of[p].Size.Y)
}

func TestABreakClearingAtTheEndOfItsBlockMakesItHoldTheFloats(t *testing.T) {
	p := el(dom.P, block, el(dom.Div, float(computed.FloatLeft, 10, 30)), text("H"), el(dom.Br,
		clearing(computed.ClearLeft)))
	after := el(dom.P, block, text("H"))
	tr := lay(el(dom.Div, width(60), p, after), 200)
	assert.Equal(t, float32(30), tr.Of[p].Size.Y)
	assert.Equal(t, []fragmentAt{{"H", 0, 0}}, fragments(tr.Of[after]), "below the float, at the left edge")
}

func TestABreakEndsItsLineWithTheElementsItCloses(t *testing.T) {
	span := el(dom.Span, nil, text("H"), el(dom.Br, clearing(computed.ClearBoth)))
	p := el(dom.P, block, el(dom.Div, float(computed.FloatLeft, 10, 30)), span, text("H"))
	tr := lay(el(dom.Div, width(60), p), 200)
	assert.Equal(t, geom.Rect{X: 10, W: 10, H: 10}, tr.Of[span].Rect(), "the span ends on the break's line")
	assert.Equal(t, []fragmentAt{{"H", 10, 0}, {"H", 10, 10}}, fragments(tr.Of[p]),
		"a break before the end of an element clears nothing, as Chrome's")
}

func TestBlocksAfterOneWhoseMarginsLeaveTheirParentClearItsFloatsWhereTheyStand(t *testing.T) {
	f := el(dom.Div, float(computed.FloatLeft, 10, 30))
	p := el(dom.P, func(st *computed.Computed) {
		st.Display, st.Margin.Top, st.Margin.Bottom = computed.Block, computed.Px(10), computed.Px(10)
	}, f, text("H"))
	outer := el(dom.Div, block, p)
	cleared := el(dom.Div, func(st *computed.Computed) { st.Display, st.Clear = computed.Block, computed.ClearBoth },
		text("H"))
	tr := lay(el(dom.Div, width(60), outer, cleared), 200)
	bottom := tr.Of[outer].Pos.Y + tr.Of[p].Pos.Y + tr.Of[f].Pos.Y + tr.Of[f].Size.Y
	assert.Equal(t, bottom, tr.Of[cleared].Pos.Y)
}

func TestAZeroWidthFloatLeavesABlockFormattingContextItsRoom(t *testing.T) {
	bfc := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.FlowRoot = computed.Block, true
		st.Margin.Left, st.Margin.Right = computed.Px(-50), computed.Px(-50)
		st.Size.Height = computed.Px(100)
	})
	tr := lay(el(dom.Div, func(st *computed.Computed) {
		width(100)(st)
		st.Margin.Left = computed.Px(50)
	}, el(dom.Div, float(computed.FloatRight, 0, 150)), bfc), 400)
	assert.Equal(t, geom.Rect{W: 200, H: 100}, geom.Rect{W: tr.Of[bfc].Rect().W, H: tr.Of[bfc].Rect().H},
		"its negative margins reach past the float of no width, as Chrome's")
}

// A float too wide for its padded block goes under a float before the block only where that
// one reaches into its content.
func TestAFloatTooWideForItsBlockStandsBesideAFloatInThePadding(t *testing.T) {
	for outer, top := range map[float32]float32{22: 0, 30: 0, 31: 30} {
		for _, side := range []computed.Float{computed.FloatLeft, computed.FloatRight} {
			wide := el(dom.Div, float(side, 90, 12))
			block := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.Block
				st.Size.Width = computed.Px(40)
				st.Padding.Left, st.Padding.Right = computed.Px(30), computed.Px(30)
			}, wide)
			before := el(dom.Div, float(computed.FloatLeft, outer, 30))

			tr := lay(el(dom.Div, width(200), before, block), 600)

			assert.InDelta(t, top, at(tr.Of[wide]).Y, 0.01, "beside a float %v wide", outer)
		}
	}
}

// Two floats that add up to the padding end at it, though their sum rounds to more.
func TestAFloatTooWideForItsBlockStandsBesideFloatsThatFillThePadding(t *testing.T) {
	for _, pair := range []struct{ first, second, padding float32 }{
		{0.1, 0.6, 0.7},
		{7.3, 14.6, 21.9},
		{29.6, 29.7, 59.3},
	} {
		assert.Greater(t, pair.first+pair.second, pair.padding)
		wide := el(dom.Div, float(computed.FloatLeft, 90, 12))
		block := el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.Block
			st.Size.Width = computed.Px(40)
			st.Padding.Left = computed.Px(pair.padding)
		}, wide)
		first := el(dom.Div, float(computed.FloatLeft, pair.first, 30))
		second := el(dom.Div, float(computed.FloatLeft, pair.second, 30))

		tr := lay(el(dom.Div, width(200), first, second, block), 600)

		assert.InDelta(t, 0, at(tr.Of[wide]).Y, 0.01, "%v", pair)
	}
}

// A float in a block wider than its formatting context goes to the block's own edge, on the
// side the block overflows too, with a float before the block as without one.
func TestAFloatInABlockWiderThanItsContextGoesToTheBlocksEdge(t *testing.T) {
	for dir, left := range map[computed.Direction]float32{computed.LTR: 0, computed.RTL: -60} {
		for _, before := range []float32{0, 22} {
			first := el(dom.Div, float(computed.FloatLeft, 20, 12))
			last := el(dom.Div, float(computed.FloatRight, 20, 12))
			block := el(dom.Div, width(260), first, last)
			kids := []*dom.Node{block}
			beside := float32(0)
			if before > 0 {
				kids = []*dom.Node{el(dom.Div, float(computed.FloatLeft, before, 30)), block}
				beside = before - left
			}
			context := func(st *computed.Computed) {
				st.Display, st.Dir = computed.Block, dir
				st.Size.Width = computed.Px(200)
			}

			tr := lay(el(dom.Div, context, kids...), 600)

			assert.InDelta(t, left, tr.Of[block].Pos.X, 0.01)
			assert.InDelta(t, beside, tr.Of[first].Pos.X, 0.01, "%v, after a float %v wide", dir, before)
			assert.InDelta(t, 240, tr.Of[last].Pos.X, 0.01, "%v, after a float %v wide", dir, before)
		}
	}
}
