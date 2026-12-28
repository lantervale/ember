package layout //nolint:testpackage // tests the bidi pieces of inline layout

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

func rtl(edit func(*computed.Computed)) func(*computed.Computed) {
	return func(st *computed.Computed) {
		if edit != nil {
			edit(st)
		}
		st.Dir = computed.RTL
	}
}

func inlineEl(children ...*dom.Node) *dom.Node { return el(dom.Span, nil, children...) }

func TestABreakEndsItsLineOnTheLineEndSide(t *testing.T) {
	br := el(dom.Br, nil)
	p := el(dom.P, rtl(width(100)), inlineEl(text("HHH")), br, inlineEl(text("HH")))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, float32(70), tr.Of[br].Pos.X, "left of the first line's text, at its end")
}

func TestARightToLeftItemsMarkerStandsOnItsRight(t *testing.T) {
	a := el(dom.Li, rtl(listItem(computed.ListDisc)), text("HH"))
	b := el(dom.Li, rtl(listItem(computed.ListDisc)), text("HH"))
	dom.Data(b).SetMarkerText("12. ")
	dom.Data(b).SetHasMarkerText(true)
	tr := lay(el(dom.Div, width(100), el(dom.Ol, rtl(func(st *computed.Computed) {
		st.Display = computed.Block
		st.Padding.Right = computed.Px(40)
	}), a, b)), 200)
	disc := markerOfBox(tr.Of[a])
	assert.Greater(t, disc.Pos.X, float32(60), "past the content's right")
	assert.Less(t, disc.Pos.X+disc.Size.X, float32(100), "within the list's padding")
	num := markerOfBox(tr.Of[b])
	assert.Equal(t, float32(60), num.Pos.X, "a number starts where the content ends")
	assert.Equal(t, " .12", num.Lines[0].Text, "the number in a right-to-left line")
}

func TestVisualText(t *testing.T) {
	assert.Equal(t, "abc", visualText("abc", 0))
	assert.Equal(t, "גבא", visualText("אבג", 0))
	assert.Equal(t, "12 בא", visualText("אב 12", 1))
	assert.Equal(t, "(א)", visualText("(א)", 1), "brackets mirrored")
}

func TestAnOverrideControlStandsWithTheTextItOpens(t *testing.T) {
	inner := text("\u202eTSET")
	p := el(dom.P, func(st *computed.Computed) { block(st); width(400)(st) }, text("TE"), inlineEl(inner),
		text("\u202dST"))
	lines := lay(p, 400).Of[inner].Lines
	if assert.Len(t, lines, 1, "the control and its text one fragment, at one level") {
		assert.Equal(t, "TEST\u202e", lines[0].Shown())
	}
}

func TestABlockOverridingBidiShowsItsTextInItsDirection(t *testing.T) {
	override := func(dir computed.Direction) func(*computed.Computed) {
		return func(st *computed.Computed) {
			st.Dir = dir
			st.Bidi = computed.BidiOverride
			st.Display = computed.Block
		}
	}
	shown := func(b *box.Box) []string {
		var out []string
		for _, c := range b.Children {
			for _, f := range c.Lines {
				out = append(out, f.Shown())
			}
		}
		return out
	}
	rtlP := el(dom.P, override(computed.RTL), text("txeT relliF"), el(dom.Br, nil), text("dc"))
	ltrP := el(dom.P, override(computed.LTR), text("ab אבג"))
	tr := lay(el(dom.Div, block, rtlP, ltrP), 400)
	assert.Equal(t, []string{"Filler Text", "cd"}, shown(tr.Of[rtlP]), "each line, past the break too")
	assert.Equal(t, []string{"ab אבג"}, shown(tr.Of[ltrP]), "Hebrew left to right, as written")
}

func TestASpanBidiSplitsIsInPartsEachWithItsOwnEdges(t *testing.T) {
	framed := func(st *computed.Computed) {
		st.Border, st.BorderStyle = computed.All[float32](2), computed.All(computed.BorderSolid)
	}
	bdo := func(st *computed.Computed) { st.Dir, st.Bidi = computed.RTL, computed.BidiOverride }
	span := el(dom.Span, framed, text("ab"), el(dom.Span, bdo, text("cd")))
	tr := lay(el(dom.P, func(st *computed.Computed) { block(st); width(400)(st) }, span, el(dom.Span, bdo, text("ef"))),
		400)
	b := tr.Of[span]
	require.Len(t, b.Fragments, 2, "ab, then fe of the other span, then dc")
	assert.Nil(t, b.Ends, "its start before ab on the first, its end after dc on the last")
	assert.Equal(t, float32(2*10+2), b.Fragments[0].W, "ab and its left border")
	assert.Equal(t, b.Fragments[0].X+b.Fragments[0].W+2*10, b.Fragments[1].X, "fe stands between them")

	rtlSpan := el(dom.Span, func(st *computed.Computed) { framed(st); st.Dir = computed.RTL }, text("aaaa bbbb"))
	tr = lay(el(dom.P, func(st *computed.Computed) { block(st); width(50)(st) }, rtlSpan), 400)
	b = tr.Of[rtlSpan]
	require.Len(t, b.Fragments, 2)
	assert.Equal(t, []box.Ends{box.RightEnd, box.LeftEnd}, b.Ends,
		"right to left, its start on the right of its first line, its end on the left of its last")
}

func TestLineAndParagraphSeparatorsEndTheirLines(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) { block(st); width(400)(st) }, text("ab\u2028cd \u2029 ef"))
	assert.Equal(t, []string{"ab", "cd", "ef"}, lines(lay(p, 400).Of[p]), "a break each, the spaces after them dropped")
}

func TestIsolatesSideBySideAreOrderedApart(t *testing.T) {
	bdo := func(st *computed.Computed) { st.Dir, st.Bidi = computed.RTL, computed.BidiIsolateOverride }
	cd, ef := el(dom.Span, bdo, text("cd")), el(dom.Span, bdo, text("ef"))
	tr := lay(el(dom.P, func(st *computed.Computed) { block(st); width(400)(st) }, text("ab "), cd, ef), 400)
	assert.Less(t, tr.Of[cd].Pos.X, tr.Of[ef].Pos.X,
		"each its own isolate, in the order they come, as Chrome's bdo")
}

func TestASpansMarginsStandOnItsSidesInALineOfEvenLevelsUnderRTL(t *testing.T) {
	margins := func(st *computed.Computed) { st.Margin.Left, st.Margin.Right = computed.Px(5), computed.Px(5) }
	marginLeft := func(st *computed.Computed) { st.Margin.Left = computed.Px(5) }
	mid := el(dom.Span, rtl(margins), text("BB"))
	last := el(dom.Span, rtl(marginLeft), text("B"))
	isolated := func(st *computed.Computed) {
		width(100)(st)
		st.Bidi = computed.BidiIsolate
	}
	p := el(dom.P, rtl(isolated), text("AA"), mid, text("A"))
	q := el(dom.P, rtl(isolated), text("AA"), last)
	tr := lay(el(dom.Div, block, p, q), 200)

	assert.Equal(t, geom.V2(65, 0), tr.Of[mid].Pos, "AA at the right, then its margin, its text, its margin, A")
	assert.Equal(t, float32(20), tr.Of[mid].Size.X, "the margins stand outside the span's box")
	assert.Equal(t, geom.V2(90, 0), tr.Of[last].Pos, "its margin-left on its left, the line's end side")
	assert.Equal(t, float32(10), tr.Of[last].Size.X)
	assert.Equal(t, geom.Rect{W: 10, H: 10}, tr.Of[last].Children[0].Lines[0].Rect, "the text stands where the box does")
}

func TestTheSpacesEndingALatinLineOfAnRTLParagraphHangAtItsEnd(t *testing.T) {
	spans := func(ws computed.WhiteSpace) (*dom.Node, *dom.Node, *dom.Node) {
		padded := rtl(func(st *computed.Computed) {
			st.Padding.Left, st.Padding.Right = computed.Px(3), computed.Px(3)
			st.WhiteSpace = ws
		})
		alpha, beta := el(dom.Span, padded, text("alpha")), el(dom.Span, padded, text("beta   "))
		p := el(dom.P, rtl(func(st *computed.Computed) { width(155)(st); st.WhiteSpace = ws }),
			alpha, text("  "), beta, text("    "), el(dom.Span, padded, text("gamma")))
		return p, alpha, beta
	}

	p, alpha, beta := spans(computed.Normal)
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, geom.V2(43, 0), tr.Of[alpha].Pos, "alpha, a space and beta from the right: the last space is dropped")
	assert.Equal(t, geom.V2(109, 0), tr.Of[beta].Pos, "beta's padding on both sides of its text")
	assert.Equal(t, float32(46), tr.Of[beta].Size.X)
	assert.Len(t, tr.Of[beta].Fragments, 1)

	p, alpha, beta = spans(computed.PreWrap)
	tr = lay(el(dom.Div, block, p), 200)
	assert.Equal(t, geom.V2(36, 0), tr.Of[alpha].Pos,
		"the spaces kept after beta hang at the line's end, on the left, with beta's end padding")
	assert.Equal(t, geom.V2(3, 0), tr.Of[beta].Pos, "beta's box reaches from its end padding past alpha to its text")
	assert.Equal(t, float32(152), tr.Of[beta].Size.X)
	assert.Len(t, tr.Of[beta].Fragments, 2)
}

func TestASpaceHangingFromASpanStaysApartFromItsTextOfTheOtherDirection(t *testing.T) {
	type part struct {
		text  string
		start int32
		rtl   bool
		x     float32
	}
	for name, c := range map[string]struct {
		dir         computed.Direction
		held, after string
		want        []part
	}{
		"Latin in a right-to-left paragraph": {
			computed.RTL, "HHHH ", "HHHHH",
			[]part{{" ", 4, true, 0}, {"HHHH", 0, false, 10}},
		},
		"Hebrew in a left-to-right paragraph": {
			computed.LTR, "אבגד ", "הוזחט",
			[]part{{"אבגד", 0, true, 0}, {" ", 4, false, 40}},
		},
	} {
		held := text(c.held)
		p := el(dom.P, func(st *computed.Computed) {
			st.Display = computed.Block
			st.Dir = c.dir
			st.WhiteSpace = computed.PreWrap
			st.Size.Width = computed.Px(60)
		}, el(dom.Span, whiteSpace(computed.PreWrap), held), text(c.after))

		var got []part
		for _, f := range lay(p, 60).Of[held].Lines {
			got = append(got, part{f.Text, f.Start, f.RTL, f.Rect.X})
		}

		assert.Equal(t, c.want, got, name)
	}
}

func TestAKeptTabEndingALatinLineOfAnRTLParagraphHangsAtItsEnd(t *testing.T) {
	padded := rtl(func(st *computed.Computed) {
		st.Padding.Left, st.Padding.Right = computed.Px(3), computed.Px(3)
		st.WhiteSpace = computed.PreWrap
	})
	alpha := el(dom.Span, padded, text("alpha"))
	beta := el(dom.Span, padded, text("beta\t"))
	gamma := el(dom.Span, padded, text("gamma"))
	p := el(dom.P, rtl(tabbed(computed.PreWrap, 40, width(130))), alpha, text("\t"), beta, text("\t"), gamma)

	tr := lay(el(dom.Div, block, p), 200)

	// alpha 56 wide, a tab to 80, beta's padding and text to 123: beta's own tab reaches 160
	// and its end padding 163, then the tab to 200 and gamma would be 256
	assert.Equal(t, geom.V2(74, 0), tr.Of[alpha].Pos, "alpha at the line's start, the right")
	assert.Equal(t, geom.V2(-33, 0), tr.Of[beta].Pos,
		"beta, its tab and its end padding on the first line, the tab hanging past its left end")
	assert.Equal(t, float32(83), tr.Of[beta].Size.X)
	assert.Len(t, tr.Of[beta].Fragments, 1, "beta's text, tab and padding side by side")
	assert.Equal(t, float32(74), tr.Of[gamma].Pos.X, "gamma starts the second line at its right")
	assert.Greater(t, tr.Of[gamma].Pos.Y, float32(0))
}

func TestABoxAnchoredAfterTheDroppedSpaceOfAnRTLLineStandsAtItsTextsEnd(t *testing.T) {
	abs := el(dom.Span, func(st *computed.Computed) {
		st.Display, st.StaticInline = computed.Block, true
		st.Position = computed.Absolute
		st.Size = computed.Size[computed.Length]{Width: computed.Px(8), Height: computed.Px(8)}
	})
	s := el(dom.Span, nil, text("ab "), abs)
	p := el(dom.P, rtl(width(100)), s)
	nodes := laidNodes(el(dom.Div, block, p), 200)

	o := nodes[p].inline.oofOf(nodes[abs])
	if !assert.NotNil(t, o) {
		return
	}
	assert.Equal(t, point{80, 0}, o.static, "left of the Latin text, where its line ends, the space dropped")
}
