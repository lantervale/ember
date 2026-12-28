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

func clamped(lines int, keeps bool) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display, st.FlowRoot = computed.Block, true
		width(60)(st)
		if keeps {
			st.WebkitBox, st.BoxVertical, st.WebkitLineClamp = true, true, lines
			return
		}
		st.LineClamp = lines
	}
}

// textsOf is the text of each line n draws, laid out in root.
func textsOf(root, n *dom.Node) []string {
	tr := lay(root, 200)
	var out []string
	for _, k := range tr.Of[n].Children {
		for _, f := range k.Lines {
			out = append(out, f.Text)
		}
	}
	return out
}

func TestALineClampEndsItsLastLineInAnEllipsis(t *testing.T) {
	d := el(dom.Div, clamped(2, true), text("HH HH HH HH HH HH"))
	tr := lay(el(dom.Div, block, d), 200)
	assert.Equal(t, float32(20), tr.Of[d].Size.Y, "two lines of 10")
	frags := tr.Of[d].Children[0].Lines
	require.Len(t, frags, 4, "-webkit-line-clamp draws the lines after its own")
	assert.Equal(t, "HH HH", frags[1].Text, "the line fits with its ellipsis")
	assert.Equal(t, "…", frags[2].Text)
	assert.True(t, frags[2].Ellipsis)
	assert.Equal(t, "HH HH", frags[3].Text)
}

func TestALineClampCutsItsLastLineForTheEllipsis(t *testing.T) {
	d := el(dom.Div, clamped(1, false), text("HHHHHH HH"))
	assert.Equal(t, []string{"HHHHH", "…"}, textsOf(el(dom.Div, block, d), d),
		"six glyphs and the ellipsis are wider than 60; line-clamp draws nothing after its lines")
}

// ellipsisAt is where the "…" of a line in n stands, from n's corner; false where no line has
// one.
func ellipsisAt(n *box.Box) (geom.Rect, bool) {
	for _, k := range n.Children {
		r, ok := ellipsisAt(k)
		for _, f := range k.Lines {
			if f.Ellipsis {
				r, ok = f.Rect, true
			}
		}
		if ok {
			r.X, r.Y = r.X+k.Pos.X, r.Y+k.Pos.Y

			return r, true
		}
	}

	return geom.Rect{}, false
}

func TestTheEllipsisOfAClampComesAfterWhateverEndsItsLine(t *testing.T) {
	br := func() *dom.Node { return el(dom.Br, nil) }
	wide := func(w float32) *dom.Node {
		return el(dom.Span, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.Size = computed.Size[computed.Length]{Width: computed.Px(w), Height: computed.Px(5)}
		})
	}
	kept := func(st *computed.Computed) { st.WhiteSpace = computed.Pre }
	right := func(st *computed.Computed) { st.TextAlign = computed.Right }
	rtl := func(st *computed.Computed) { st.Dir = computed.RTL }

	for name, c := range map[string]struct {
		edit func(st *computed.Computed)
		held []*dom.Node
		x    float32
	}{
		"a line break":             {nil, []*dom.Node{text("H"), br(), text("HH"), br(), text("H")}, 20},
		"a newline kept":           {kept, []*dom.Node{text("H\nHH\nH")}, 20},
		"a space, a line break":    {nil, []*dom.Node{text("H"), br(), text("HH "), br(), text("H")}, 20},
		"a box":                    {nil, []*dom.Node{text("H"), br(), wide(15), br(), text("H")}, 15},
		"a box as wide as it":      {nil, []*dom.Node{text("H"), br(), wide(60), br(), text("H")}, 60},
		"nothing":                  {nil, []*dom.Node{text("H"), br(), br(), text("H")}, 0},
		"flush right, past it":     {right, []*dom.Node{text("H"), br(), text("HH"), br(), text("H")}, 60},
		"right to left, before it": {rtl, []*dom.Node{text("H"), br(), text("HH"), br(), text("H")}, 30},
	} {
		t.Run(name, func(t *testing.T) {
			d := el(dom.Div, func(st *computed.Computed) {
				clamped(2, true)(st)
				if c.edit != nil {
					c.edit(st)
				}
			}, c.held...)

			at, ok := ellipsisAt(lay(el(dom.Div, block, d), 200).Of[d])

			require.True(t, ok)
			assert.InDelta(t, c.x, at.X, 0.01)
			assert.InDelta(t, 10, at.Y, 0.01, "on the second line")
		})
	}
}

// The last line shown is blank, as in a text that keeps its line breaks: it holds nothing at all,
// where every other line has a piece at least.
func TestAClampEndsOnABlankLine(t *testing.T) {
	for name, c := range map[string]struct {
		space computed.WhiteSpace
		said  string
		lines int
	}{
		"between two lines":              {computed.Pre, "HH\n\nHH", 2},
		"before the first":               {computed.Pre, "\n\nHH", 1},
		"wrapped":                        {computed.PreWrap, "HH\n\nHH", 2},
		"after a line separator, normal": {computed.Normal, "\u2028HH", 1},
	} {
		for _, keeps := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, -webkit-: %v", name, keeps), func(t *testing.T) {
				d := el(dom.Div, func(st *computed.Computed) {
					clamped(c.lines, keeps)(st)
					st.WhiteSpace = c.space
				}, text(c.said))

				at, ok := ellipsisAt(lay(el(dom.Div, block, d), 200).Of[d])

				require.True(t, ok)
				assert.Zero(t, at.X, "alone on its line, as Chrome's")
				assert.InDelta(t, 10*(c.lines-1), at.Y, 0.01)
			})
		}
	}
}

func TestTheEllipsisOfAClampIsAsWideAsItsBlocksFontHasIt(t *testing.T) {
	big := func(st *computed.Computed) { st.Font.Size *= 2 }
	widthIn := func(edit func(st *computed.Computed)) float32 {
		d := el(dom.Div, clamped(1, true), el(dom.B, edit, text("H")), el(dom.Br, nil), text("H"))
		at, ok := ellipsisAt(lay(el(dom.Div, block, d), 200).Of[d])
		require.True(t, ok)

		return at.W
	}

	assert.InDelta(t, widthIn(nil), widthIn(big), 0.01, "whatever the last word's")
}

func TestTheFirstCharacterOfAClampedLineStaysHoweverNarrow(t *testing.T) {
	d := el(dom.Div, func(st *computed.Computed) {
		clamped(1, true)(st)
		width(5)(st)
	}, text("HH HH"))

	assert.Equal(t, []string{"H", "…"}, textsOf(el(dom.Div, block, d), d)[:2])
}

func TestTheEllipsisOfALineClampTakesThePlaceOfItsFirstCharacter(t *testing.T) {
	d := el(dom.Div, func(st *computed.Computed) {
		clamped(1, false)(st)
		width(5)(st)
	}, text("HH HH"))

	assert.Equal(t, []string{"…"}, textsOf(el(dom.Div, block, d), d), "as CSS has it")
}

func TestTheFirstCharacterOfACutLineStaysInAnInlineElement(t *testing.T) {
	d := el(dom.Div, func(st *computed.Computed) {
		block(st)
		width(5)(st)
		st.Ellipsis = true
		st.Overflow.Width = computed.Hidden
	}, el(dom.Span, nil, text("HH")))

	tr := lay(el(dom.Div, block, d), 200)
	at, ok := ellipsisAt(tr.Of[d])

	require.True(t, ok)
	assert.InDelta(t, 10, at.X, 0.01, "after the first character, which its edge does not stop")
}

func TestTheSpaceACutLeavesBeforeAnEllipsis(t *testing.T) {
	for name, c := range map[string]struct {
		keeps bool
		wide  float32
		want  string
	}{
		"as Chrome keeps it":             {true, 62, "HHHH "},
		"with no room to spare":          {true, 60, "HHHH"},
		"under line-clamp, as CSS drops": {false, 62, "HHHH"},
	} {
		t.Run(name, func(t *testing.T) {
			d := el(dom.Div, func(st *computed.Computed) {
				clamped(1, c.keeps)(st)
				width(c.wide)(st)
				st.WhiteSpace = computed.NoWrapSpace
			}, text("HHHH HHHHHHHH"), el(dom.Br, nil), text("H"))

			assert.Equal(t, []string{c.want, "…"}, textsOf(el(dom.Div, block, d), d)[:2])
		})
	}
}

func threeTall(st *computed.Computed) {
	block(st)
	st.Size.Height = computed.Px(3)
}

func TestAClampByHeightAfterAnEmptyBlockEndsInNoEllipsis(t *testing.T) {
	for name, c := range map[string]struct {
		clamp    func(st *computed.Computed)
		empty    func(st *computed.Computed)
		ellipsis bool
	}{
		"by height":               {clampedByHeight, block, false},
		"by height, a block of 3": {clampedByHeight, threeTall, true},
		"by lines":                {clamped(2, false), block, true},
	} {
		t.Run(name, func(t *testing.T) {
			d := el(dom.Div, c.clamp, el(dom.P, block, text("H"), el(dom.Br, nil), text("H")), el(dom.Div, c.empty),
				el(dom.P, block, text("H")))

			_, ok := ellipsisAt(lay(el(dom.Div, block, d), 200).Of[d])

			assert.Equal(t, c.ellipsis, ok)
		})
	}
}

// clampedByHeight clamps at the last line a height of 20, two lines, holds.
func clampedByHeight(st *computed.Computed) {
	st.Display, st.ClampAuto = computed.Block, true
	width(60)(st)
	st.MaxSize.Height = computed.Px(20)
}

func TestABoxCutFromAnEllipsizedLineIsNotDrawn(t *testing.T) {
	small := func() *dom.Node {
		return el(dom.Span, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.Size = computed.Size[computed.Length]{Width: computed.Px(20), Height: computed.Px(5)}
		})
	}
	stays, goes := small(), small()
	d := el(dom.Div, clamped(1, true), text("HH"), stays, goes, el(dom.Br, nil), text("H"))

	tr := lay(el(dom.Div, block, d), 200)

	assert.False(t, tr.Of[stays].Discarded)
	assert.True(t, tr.Of[goes].Discarded)
}

func TestALineClampEndingWithItsTextHasNoEllipsis(t *testing.T) {
	d := el(dom.Div, clamped(2, false), text("HH HH HH HH"))
	tr := lay(el(dom.Div, block, d), 200)
	assert.Equal(t, []string{"HH HH", "HH HH"}, textsOf(el(dom.Div, block, d), d))
	assert.Equal(t, float32(20), tr.Of[d].Size.Y)
}

func TestALineClampCountsTheLinesOfTheBlocksInIt(t *testing.T) {
	first := el(dom.P, block, text("HH HH HH"))
	second := el(dom.P, func(st *computed.Computed) { st.Display = computed.Block; st.Padding.Bottom = computed.Px(4) },
		text("HH HH HH"))
	after := el(dom.P, block, text("HH"))
	d := el(dom.Div, clamped(3, true), first, second, after)
	tr := lay(el(dom.Div, block, d), 200)
	assert.Equal(t, float32(34), tr.Of[d].Size.Y, "two lines, one, and the padding below it")
	assert.Equal(t, float32(14), tr.Of[second].Size.Y, "the block holding the clamp ends below its line")
	assert.Equal(t, float32(34), tr.Of[after].Pos.Y, "a block after it stands after it")
	assert.Equal(t, []string{"HH HH", "…"}, lines(tr.Of[second])[:2], "more follows the clamp")
}

func TestLineClampDiscardsTheBlocksAfterItsLastLine(t *testing.T) {
	kept := el(dom.P, block, text("HH HH HH"))
	after := el(dom.P, block, text("HH"))
	d := el(dom.Div, clamped(2, false), kept, after)
	tr := lay(el(dom.Div, block, d), 200)
	assert.False(t, tr.Of[kept].Discarded)
	assert.True(t, tr.Of[after].Discarded, "laid out, never drawn")
	assert.Equal(t, float32(20), tr.Of[after].Pos.Y)

	kept, after = el(dom.P, block, text("HH HH HH")), el(dom.P, block, text("HH"))
	d = el(dom.Div, clamped(2, true), kept, after)
	tr = lay(el(dom.Div, block, d), 200)
	assert.False(t, tr.Of[after].Discarded, "-webkit-line-clamp draws it")
}

func TestLineClampHidesTheLinesOfAnInlinePastItsLast(t *testing.T) {
	s := el(dom.Span, nil, text("HH HH HH HH HH HH"))
	d := el(dom.Div, clamped(2, false), s)
	tr := lay(el(dom.Div, block, d), 200)
	assert.Len(t, tr.Of[s].Fragments, 3, "laid out on every line, as Chrome's client rects")
	assert.Equal(t, 1, tr.Of[s].Hidden)

	s = el(dom.Span, nil, text("HH HH HH HH HH HH"))
	tr = lay(el(dom.Div, block, el(dom.Div, clamped(2, true), s)), 200)
	assert.Zero(t, tr.Of[s].Hidden, "-webkit-line-clamp draws it")
}

func TestLineClampDiscardsTheAtomicInlinesOfTheLinesPastItsLast(t *testing.T) {
	kept := el(dom.Span, inlineBlock, text("HH"))
	after := el(dom.Span, inlineBlock, text("HH"))
	d := el(dom.Div, clamped(1, false), kept, text(" HH HH HH "), after)
	tr := lay(el(dom.Div, block, d), 200)
	assert.False(t, tr.Of[kept].Discarded, "on the line shown")
	assert.True(t, tr.Of[after].Discarded, "laid out on a line past the last, never drawn")

	after = el(dom.Span, inlineBlock, text("HH"))
	d = el(dom.Div, clamped(1, true), el(dom.Span, inlineBlock, text("HH")), text(" HH HH HH "), after)
	tr = lay(el(dom.Div, block, d), 200)
	assert.False(t, tr.Of[after].Discarded, "-webkit-line-clamp draws it")
}

func TestLineClampDiscardsTheFloatsAfterItsLastLine(t *testing.T) {
	float := func(st *computed.Computed) {
		st.Display, st.Float, st.Size.Width = computed.Block, computed.FloatLeft, computed.Px(10)
	}
	before, after := el(dom.Div, float, text("H")), el(dom.Div, float, text("H"))
	d := el(dom.Div, clamped(1, false), before, el(dom.P, block, text("HH HH HH")), after)
	tr := lay(el(dom.Div, block, d), 200)
	assert.False(t, tr.Of[before].Discarded)
	assert.True(t, tr.Of[after].Discarded)
}

func longFloat(st *computed.Computed) {
	st.Display, st.Float = computed.Block, computed.FloatLeft
	st.Size = computed.Size[computed.Length]{Width: computed.Px(10), Height: computed.Px(100)}
}

func TestLineClampDiscardsTheFloatsOfTheLinesPastItsLast(t *testing.T) {
	for name, c := range map[string]struct {
		keeps         bool
		first, second string
		discarded     bool
	}{
		"on a line past the last":               {false, "HH HH HH HH HH HH", "", true},
		"on the last line":                      {false, "HH HH H", " HH HH HH", false},
		"past the last of a -webkit-line-clamp": {true, "HH HH HH HH HH HH", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			float := el(dom.Div, longFloat)
			d := el(dom.Div, clamped(2, c.keeps), text(c.first), float, text(c.second))
			tr := lay(el(dom.Div, block, d), 200)
			assert.Equal(t, c.discarded, tr.Of[float].Discarded)
		})
	}
}

func TestOnlyALineClampThatHidesLinesCutsFloats(t *testing.T) {
	for name, c := range map[string]struct {
		keeps, cuts bool
		said        string
	}{
		"lines past the last":                      {false, true, "HH HH HH HH HH HH"},
		"no more lines than it shows":              {false, false, "H"},
		"lines past a -webkit-line-clamp's, drawn": {true, false, "HH HH HH HH HH HH"},
	} {
		t.Run(name, func(t *testing.T) {
			d := el(dom.Div, clamped(2, c.keeps), el(dom.Div, longFloat), text(c.said))

			tr := lay(el(dom.Div, block, d), 200)

			assert.Equal(t, c.cuts, tr.Of[d].CutsFloats)
		})
	}
}

func TestAFloatALineClampHidesMakesNothingTaller(t *testing.T) {
	float := el(dom.Div, longFloat)
	d := el(dom.Div, clamped(2, false), text("HH HH HH HH HH HH"), float)
	scroller := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, d)
	tr := lay(el(dom.Div, block, scroller), 200)

	assert.InDelta(t, 20, tr.Of[d].Size.Y, 0.01, "its two lines")
	assert.InDelta(t, 20, tr.Of[scroller].Content.Y, 0.01, "there is nothing to scroll to")
}

func TestLineClampAutoShowsTheLinesItsHeightHolds(t *testing.T) {
	auto := func(edit func(*computed.Computed)) func(*computed.Computed) {
		return func(st *computed.Computed) {
			width(60)(st)
			st.ClampAuto = true
			edit(st)
		}
	}
	d := el(dom.Div, auto(func(st *computed.Computed) { st.MaxSize.Height = computed.Px(25) }), text("HH HH HH HH HH HH"))
	tr := lay(el(dom.Div, block, d), 200)
	assert.Equal(t, float32(20), tr.Of[d].Size.Y, "the two lines 25 holds")
	assert.Equal(t, []string{"HH HH", "HH HH", "…"}, lines(tr.Of[d]))

	p := el(dom.P, block, text("HH HH HH HH"))
	d = el(dom.Div, auto(func(st *computed.Computed) { st.Size.Height = computed.Px(15) }), p, el(dom.P, block,
		text("HH")))
	tr = lay(el(dom.Div, block, d), 200)
	assert.Equal(t, float32(15), tr.Of[d].Size.Y)
	assert.Equal(t, float32(10), tr.Of[p].Size.Y, "the block ends below the one line 15 holds")

	d = el(dom.Div, auto(func(*computed.Computed) {}), text("HH HH HH HH HH HH"))
	assert.Equal(t, float32(30), lay(el(dom.Div, block, d), 200).Of[d].Size.Y, "nothing limits it")
}

func TestLinesHeldAreTheMostWhoseHeightFits(t *testing.T) {
	laid := func(lines int) (float32, int) { return float32(min(lines, 7)*10 + 4), 7 }
	assert.Equal(t, 3, linesHeld(35, laid))
	assert.Equal(t, 2, linesHeld(33, laid))
	assert.Equal(t, 0, linesHeld(80, laid), "all fit")
	assert.Equal(t, 0, linesHeld(none, laid))
	assert.Equal(t, 1, linesHeld(5, laid), "not even one")
}
