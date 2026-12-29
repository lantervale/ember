package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

func plus8(size style.Size) style.Size { return style.Sum(size, style.Px(8)) }

func ringIn(tone style.AnyColor) []style.Shadow {
	return []style.Shadow{{
		Spread: style.Px(3),
		Color:  tone,
		Inset:  true,
	}}
}

func TestASumIsMeasuredOnItsElement(t *testing.T) {
	t.Parallel()

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Width(style.Px(200))),
		style.Rule(inner(),
			style.FontSize(style.Px(10)),
			style.Width(style.Sum(style.Percent(100), style.Px(-40))),
			style.Height(style.Sum(style.Em(1), style.Px(8))),
		),
	))

	assert.InDelta(t, 160, p.doc.BorderBox(p.inner).W, 0.01)
	assert.InDelta(t, 18, p.doc.BorderBox(p.inner).H, 0.01)
	assert.Empty(t, p.doc.Warnings())
}

func TestAValueMadeOfAVariableFollowsIt(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	p := newVariablePage(sheetOf(style.Rule(inner(), style.Width(style.VarInto(gap, plus8)))))
	assert.InDelta(t, 20, p.doc.BorderBox(p.inner).W, 0.01, "of its first value")

	ui.SetStyled(p.outer, style.Set(gap, style.Px(40)))
	p.lay()
	assert.InDelta(t, 48, p.doc.BorderBox(p.inner).W, 0.01)

	ui.SetStyled(p.outer, style.Set(gap, style.Px(50)))
	p.lay()
	assert.InDelta(t, 58, p.doc.BorderBox(p.inner).W, 0.01)
	assert.Empty(t, p.doc.Warnings())
}

func TestAValueIsMadeOfWhatASheetSets(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	reader := sheetOf(style.Rule(inner(), style.Width(style.VarInto(gap, plus8))))

	for text, want := range map[string]float32{
		"--gap: 30px":                          38,
		"font-size: 10px; --gap: 2em":          28,
		"width: 200px; --gap: 50%":             108,
		"width: 200px; --gap: calc(50% - 8px)": 100,
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(reader, css.CSS(".outer { "+text+" }"))

			assert.InDelta(t, want, p.doc.BorderBox(p.inner).W, 0.01)
			assert.Empty(t, p.doc.Warnings())
		})
	}
}

// As calc() of a var() that is a keyword: invalid on the element, so unset, which for a
// spacing is its parent's.
func TestASumOfAVariableThatIsAKeywordLeavesThePropertyUnset(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	above := style.Rule(outer(), style.LetterSpacing(style.Px(5)))
	reader := style.Rule(inner(), style.LetterSpacing(style.VarInto(gap, plus8)))

	for name, opts := range map[string][]ui.DocumentOption{
		"set in Go":     {sheetOf(above, reader, style.Rule(outer(), style.Set(gap, style.Auto)))},
		"set by a text": {sheetOf(above, reader), css.CSS(".outer { --gap: max-content }")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var p *variablePage

			require.NotPanics(t, func() { p = newVariablePage(opts...) })

			assert.Equal(t, "5px", p.computed(p.inner, "letter-spacing"))
		})
	}
}

func TestAMistakeInAFunctionOfAVariableIsNotHidden(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	broken := func(style.Size) style.Size { panic("the program's own") }

	assert.PanicsWithValue(t, "the program's own", func() {
		newVariablePage(sheetOf(style.Rule(inner(), style.Width(style.VarInto(gap, broken)))))
	})
}

func TestAVariableGivesTheColourOfAShadow(t *testing.T) {
	t.Parallel()
	tone := style.Custom("tone", style.Hex("#ffce76"))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Set(tone, style.Hex("#ff0000"))),
		style.Rule(inner(), style.BoxShadow(style.VarInto(tone, ringIn))),
	))

	assert.Equal(t, "#ff0000 0px 0px 0px 3px inset", p.computed(p.inner, "box-shadow"))
}

func TestAValueIsMadeOfALateOne(t *testing.T) {
	t.Parallel()
	tone := style.Custom("tone", style.Hex("#ffce76"))
	shadow := style.BoxShadow(style.Into(style.Var(tone), ringIn))
	p := newVariablePage(sheetOf(style.Rule(inner(), shadow)))
	assert.Equal(t, "#ffce76 0px 0px 0px 3px inset", p.computed(p.inner, "box-shadow"), "of its first value")

	ui.SetStyled(p.outer, style.Set(tone, style.Hex("#ff0000")))
	p.lay()

	assert.Equal(t, "#ff0000 0px 0px 0px 3px inset", p.computed(p.inner, "box-shadow"))
	assert.Empty(t, p.doc.Warnings())
}

func TestAValueIsMadeOfOneMadeOfAVariable(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	wider := style.VarInto(gap, plus8)
	p := newVariablePage(sheetOf(style.Rule(inner(), style.Width(style.Into(wider, plus8)))))
	assert.InDelta(t, 28, p.doc.BorderBox(p.inner).W, 0.01, "of its first value")

	ui.SetStyled(p.outer, style.Set(gap, style.Px(40)))
	p.lay()

	assert.InDelta(t, 56, p.doc.BorderBox(p.inner).W, 0.01)
}

func TestAValueMadeOfAnInvalidOneLeavesThePropertyUnset(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	itself := func(size style.Size) style.Size { return size }
	never := style.Into(style.VarInto(gap, plus8), itself)

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.LetterSpacing(style.Px(5)), style.Set(gap, style.Auto)),
		style.Rule(inner(), style.LetterSpacing(never)),
	))

	assert.Equal(t, "5px", p.computed(p.inner, "letter-spacing"))
}

// A late value a program settles by itself may give a keyword of the cascade, and
// names no variable.
func TestAValueMadeOfALateKeywordIsTheKeyword(t *testing.T) {
	t.Parallel()
	settle := func(style.Element) (style.Value[style.Size], bool) {
		return style.Value[style.Size]{Keyword: style.Inherit}, true
	}
	inherited := &style.Late[style.Size]{For: settle}

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.PaddingLeft(style.Px(5))),
		style.Rule(inner(), style.PaddingLeft(style.Into(inherited, plus8))),
	))

	assert.Equal(t, "5px", p.computed(p.inner, "padding-left"))
}

// It has no name to be written by, which a corner asks for as it is declared.
func TestACornerIsMadeOfALateValueWithoutAVariable(t *testing.T) {
	t.Parallel()
	settle := func(style.Element) (style.Value[style.Size], bool) {
		return style.Value[style.Size]{Specified: style.Px(5)}, true
	}
	five := &style.Late[style.Size]{For: settle}

	p := newVariablePage(sheetOf(
		style.Rule(inner(), style.BorderTopLeftRadius(style.Into(five, plus8))),
	))

	assert.Equal(t, "13px", p.computed(p.inner, "border-top-left-radius"))
}

func TestAVariableGivesTheWidthOfAColumn(t *testing.T) {
	t.Parallel()
	label := style.Custom("label-width", style.Px(0))
	columns := func(width style.Size) style.TrackList {
		return style.Tracks(style.TrackOf(width), style.Fr(1))
	}

	p := newVariablePage(sheetOf(
		style.Rule(outer(),
			style.Display(style.DisplayGrid),
			style.Width(style.Px(200)),
			style.Set(label, style.Px(60)),
			style.GridTemplateColumns(style.VarInto(label, columns)),
		),
	))

	assert.InDelta(t, 60, p.doc.BorderBox(p.inner).W, 0.01)
}

// A property that takes nothing below 0 counts what a calculation comes to as 0, and
// refuses the same length written plain.
func TestASumBelowZeroCountsAsZero(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	less40 := func(size style.Size) style.Size { return style.Sum(size, style.Px(-40)) }
	itself := func(size style.Size) style.Size { return size }

	for name, c := range map[string]struct {
		inner []style.Setting
		want  float32
		warns bool
	}{
		"a plain length":       {[]style.Setting{style.Width(style.Px(-28))}, 400, true},
		"a sum of pixels":      {[]style.Setting{style.Width(style.Sum(style.Px(12), style.Px(-40)))}, 0, false},
		"a sum of percentages": {[]style.Setting{style.Width(style.Sum(style.Percent(5), style.Percent(-6)))}, 0, false},
		"a sum of two below 0": {[]style.Setting{
			style.Width(style.Sum(style.Px(-1), style.Px(-2))),
		}, 0, false},
		"a sum of one":       {[]style.Setting{style.Width(style.Sum(style.Px(-28)))}, 0, false},
		"made of a variable": {[]style.Setting{style.Width(style.VarInto(gap, less40))}, 0, false},
		"the variable below 0": {[]style.Setting{
			style.Set(gap, style.Px(-28)), style.Width(style.VarInto(gap, itself)),
		}, 400, false},
		// A registered property holds the length its calculation came to.
		"a variable set to a sum": {[]style.Setting{
			style.Set(gap, style.Sum(style.Px(12), style.Px(-40))), style.Width(style.Var(gap)),
		}, 400, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(sheetOf(
				style.Rule(outer(), style.Width(style.Px(400))),
				style.Rule(inner(), c.inner...),
			))

			assert.InDelta(t, c.want, p.doc.BorderBox(p.inner).W, 0.01)
			assert.Equal(t, c.warns, len(p.doc.Warnings()) > 0)
		})
	}
}

func TestAVariablesFirstValueIsTheLengthOfItsSum(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Sum(style.Px(12), style.Px(-40)))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Width(style.Px(400))),
		style.Rule(inner(), style.Width(style.Var(gap)), style.MarginLeft(style.Var(gap))),
	))

	assert.Equal(t, "-28px", p.computed(p.inner, "margin-left"))
	assert.InDelta(t, 428, p.doc.BorderBox(p.inner).W, 0.01, "auto, as width: -28px is")
}

func TestAFontSizeMadeOfAVariableInItsOwnFontIsACycle(t *testing.T) {
	t.Parallel()
	size := style.Custom("size", style.Px(15))

	p := newVariablePage(sheetOf(
		style.Rule(inner(), style.Set(size, style.Em(2)), style.FontSize(style.VarInto(size, plus8))),
	))

	assert.Equal(t, "16px", p.computed(p.inner, "font-size"), "the outer's")
}

func TestTheSameValueMadeOfAVariableStylesNothingBelowAgain(t *testing.T) {
	t.Parallel()
	tone := style.Custom("tone", style.Hex("#ffce76"))
	p := newVariablePage(sheetOf(style.Rule(inner(), style.BoxShadow(style.VarInto(tone, ringIn)))))
	w := p.frames()
	ui.SetStyled(p.outer, style.Set(tone, style.Hex("#ff0000")))
	w.RunFrames(2)

	ui.SetStyled(p.outer, style.Set(tone, style.Hex("#ff0000")), style.Opacity(0.5))
	w.RunFrames(1)

	assert.Equal(t, 1, p.doc.Costs().Restyled, "the outer alone")
}
