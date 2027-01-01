package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestInitialLetterTakesASizeAndASink(t *testing.T) {
	for v, want := range map[string]computed.InitialLetter{
		"normal": {}, "3": {Size: 3, Sink: 3}, "2.5": {Size: 2.5, Sink: 2}, "3 2": {Size: 3, Sink: 2},
		"2.7 drop": {Size: 2.7, Sink: 2}, "3 drop": {Size: 3, Sink: 3}, "2 raise": {Size: 2, Sink: 1},
		"1.5 4": {Size: 1.5, Sink: 4},
	} {
		_, warns := Parse("t.css", "p { initial-letter: "+v+" }")
		require.Empty(t, warns, v)
		assert.Equal(t, want, initialLetterOf(items(componentsOf(v))), v)
	}
	for _, v := range []string{"0.5", "-2", "2 1.5", "2 0", "drop", "2 3 4", "2px"} {
		_, warns := Parse("t.css", "p { initial-letter: "+v+" }")
		assert.Len(t, warns, 1, v)
	}
}

func TestAnInitialLetterIsAFloatAsTallAsItsLines(t *testing.T) {
	p := with(el(dom.P, ""), txt("Down the stairs"))
	raised := with(el(dom.P, "", "up"), txt("Raised"))
	half := with(el(dom.P, "", "half"), txt("Half"))
	root := page(p, raised, half)
	Compute(root, []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; }
		p::first-letter { initial-letter: 3; } .up::first-letter { initial-letter: 3 1; padding-top: 2px; }
		.half::first-letter { initial-letter: 2.5; }`)})
	st := dom.Data(dom.Data(p).FirstLetter()).Style
	// without fonts, a cap is an em tall and the ascent an em
	assert.Equal(t, computed.FloatLeft, st.Float)
	assert.InDelta(t, 50, st.Font.Size, 1e-4, "two lines and a cap of the paragraph")
	assert.Equal(t, computed.Px(50), st.Size.Height, "trimmed to its capitals")
	assert.InDelta(t, 2*20+(20-12)/2+10-50, st.Margin.Top.Px, 1e-4, "its baseline on the third line's")
	assert.Zero(t, st.InitialLetter.Raise)

	up := dom.Data(dom.Data(raised).FirstLetter()).Style
	assert.Equal(t, float32(40), up.InitialLetter.Raise, "two lines over the first")
	assert.InDelta(t, 40+(20-12)/2+10-50-2, up.Margin.Top.Px, 1e-4, "from the top of the room it takes")

	h := dom.Data(dom.Data(half).FirstLetter()).Style
	assert.Equal(t, float32(10), h.InitialLetter.Raise, "half a line over the first, sunk two")
	assert.InDelta(t, 10+20+(20-12)/2+10-40, h.Margin.Top.Px, 1e-4, "its baseline on the second line's")
}

// The box of a drop cap ends at its baseline, or at the bottom of its ink
// where the letter reaches under it; its baseline stays where it was.
func TestADropCapsBoxReachesTheInkUnderItsBaseline(t *testing.T) {
	t.Parallel()
	standing := with(el(dom.P, ""), txt("Down the stairs"))
	tailed := with(el(dom.P, ""), txt("Queens of the stairs"))
	root := page(standing, tailed)
	tr := NewTransitions()
	tr.MeasureInk(func(_ computed.Font, text string, _ computed.TextOrientation) (computed.Ink, bool) {
		if text == "Q" {
			return computed.Ink{Start: 1, Length: 30, Below: 8}, true
		}
		return computed.Ink{Start: 1, Length: 30}, true
	})
	tr.Compute(root, []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; }
		p::first-letter { initial-letter: 3; }`)})

	down := dom.Data(dom.Data(standing).FirstLetter()).Style
	queens := dom.Data(dom.Data(tailed).FirstLetter()).Style
	assert.Equal(t, computed.Px(50), down.Size.Height, "its capitals alone")
	assert.Equal(t, computed.Px(58), queens.Size.Height, "its capitals and its tail")
	assert.Equal(t, computed.Px(30), queens.Size.Width)
	assert.Equal(t, down.Margin.Top, queens.Margin.Top, "one baseline")
	assert.Equal(t, down.LineHeight, queens.LineHeight, "one place in the box")
}

// It stands after its paragraph's text-indent, a share of the paragraph for a percentage.
// Its box holds the text-indent it inherits, a length and not a share of its own width, and
// the letter starts after it, moved back by its bearing.
func TestADropCapsBoxHoldsTheIndentOfItsParagraph(t *testing.T) {
	t.Parallel()
	plain := with(el(dom.P, ""), txt("Down"))
	indented := with(el(dom.P, "", "in"), txt("Down"))
	shared := with(el(dom.P, "", "share"), txt("Down"))
	hung := with(el(dom.P, "", "hung"), txt("Down"))
	root := page(plain, indented, shared, hung)
	tr := NewTransitions()
	tr.MeasureInk(func(computed.Font, string, computed.TextOrientation) (computed.Ink, bool) {
		return computed.Ink{Start: 1, Length: 30}, true
	})
	tr.Compute(root, []*Sheet{sheet(t, `p::first-letter { initial-letter: 3; } .in { text-indent: 16px; }
		.share { text-indent: 10%; } .hung { text-indent: 16px hanging; }`)})
	letter := func(p *dom.Node) *computed.Computed { return dom.Data(dom.Data(p).FirstLetter()).Style }

	assert.Zero(t, letter(plain).Margin.Left.Px)
	assert.InDelta(t, 16, letter(indented).Margin.Left.Px, 1e-4)
	assert.InDelta(t, 20, letter(shared).Margin.Left.At(200), 1e-4)
	assert.Zero(t, letter(hung).Margin.Left.Px)

	assert.Equal(t, computed.Px(30), letter(plain).Size.Width)
	assert.Equal(t, computed.Px(-1), letter(plain).TextIndent)
	assert.Equal(t, computed.Px(46), letter(indented).Size.Width)
	assert.Equal(t, computed.Px(15), letter(indented).TextIndent)
	assert.Equal(t, computed.Px(30), letter(shared).Size.Width)
	assert.InDelta(t, 2, letter(shared).TextIndent.At(30), 1e-4)
	assert.Equal(t, computed.Px(-1), letter(hung).TextIndent, "a hanging indent leaves the first line")
}

// A drop cap's style starts from its paragraph's and shares its text
// group until it writes one: sizing the letter leaves the paragraph's
// font and line height as they were.
func TestADropCapLeavesItsParagraphsTextAlone(t *testing.T) {
	p := with(el(dom.P, ""), txt("Down the stairs"))
	root := page(p)
	Compute(root, []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; }
		p::first-letter { initial-letter: 3; }`)})
	letter := dom.Data(dom.Data(p).FirstLetter()).Style
	para := dom.Data(p).Style
	assert.InDelta(t, 50, letter.Font.Size, 1e-4)
	assert.InDelta(t, 10, para.Font.Size, 1e-4, "the paragraph keeps its font size")
	assert.Equal(t, computed.LineHeight{Px: 20}, para.LineHeight, "and its line height")
	assert.NotSame(t, para.Text, letter.Text, "the letter owns its text group")
}

func TestAFontLandingSizesADropCapAgain(t *testing.T) {
	p := with(el(dom.P, ""), txt("Down the stairs"))
	root := page(p)
	tr := measured()
	sheets := []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; }`)}
	tr.Compute(root, sheets)
	assert.False(t, tr.FontsChanged())

	sheets = []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; } p::first-letter { initial-letter: 2; }`)}
	tr.Compute(root, sheets)
	assert.True(t, tr.FontsChanged(), "the drop cap is sized by its capitals")
}

func TestAVerticalInitialLetterIsTheHorizontalOneTurned(t *testing.T) {
	rl := with(el(dom.P, "", "rl"), txt("Down the stairs"))
	lr := with(el(dom.P, "", "lr"), txt("Down the stairs"))
	Compute(page(rl, lr), []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; }
		p::first-letter { initial-letter: 3; padding: 1px 2px 3px 4px; }
		.rl { writing-mode: vertical-rl; } .lr { writing-mode: vertical-lr; }`)})
	top := float32(2*20 + (20-12)/2 + 10 - 50)
	st := dom.Data(dom.Data(rl).FirstLetter()).Style
	assert.Equal(t, computed.Px(50), st.Size.Width, "its capitals across the lines")
	assert.Zero(t, st.Size.Height.Px)
	assert.InDelta(t, top-2, st.Margin.Right.Px, 1e-4, "its baseline on the third line's, from the right")
	assert.Zero(t, st.Margin.Top.Px)

	st = dom.Data(dom.Data(lr).FirstLetter()).Style
	assert.Equal(t, computed.Px(50), st.Size.Width)
	assert.InDelta(t, top-4, st.Margin.Left.Px, 1e-4, "from the left")
}

// Turned in a line of mixed text, a letter's ink is centered on its capitals, and its box
// ends with it, before their baseline or past it.
func TestAVerticalDropCapEndsWhereItsInkCenteredOnTheCapitalsDoes(t *testing.T) {
	t.Parallel()
	inks := map[string]computed.Ink{
		"D": {Length: 30, Above: 50},
		"x": {Length: 30, Above: 36},
		"p": {Length: 30, Above: 36, Below: 16},
		"京": {Length: 30},
	}
	across := func(mode, letter string) computed.Length {
		p := with(el(dom.P, ""), txt(letter+" and more"))
		tr := NewTransitions()
		tr.MeasureInk(func(_ computed.Font, text string, _ computed.TextOrientation) (computed.Ink, bool) {
			return inks[text], true
		})
		tr.Compute(page(p), []*Sheet{sheet(t, `p { font-size: 10px; line-height: 20px; writing-mode: `+mode+`; }
			p::first-letter { initial-letter: 3; }`)})

		return dom.Data(dom.Data(p).FirstLetter()).Style.Size.Width
	}

	for _, mode := range []string{"vertical-rl", "vertical-lr"} {
		assert.Equal(t, computed.Px(50), across(mode, "D"), mode)
		assert.Equal(t, computed.Px(43), across(mode, "x"), mode)
		assert.Equal(t, computed.Px(51), across(mode, "p"), mode)
		assert.Equal(t, computed.Px(50), across(mode, "京"), "%s: an upright letter keeps its capitals' box", mode)
	}
	assert.Equal(t, computed.Px(66), across("sideways-rl", "p"), "down to its tail")
}
