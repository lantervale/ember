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

	assert.InDelta(t, 160, p.inner.Box().W, 0.01)
	assert.InDelta(t, 18, p.inner.Box().H, 0.01)
	assert.Empty(t, p.doc.Warnings())
}

func TestAValueMadeOfAVariableFollowsIt(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	p := newVariablePage(sheetOf(style.Rule(inner(), style.Width(style.VarInto(gap, plus8)))))
	assert.InDelta(t, 20, p.inner.Box().W, 0.01, "of its first value")

	ui.SetStyled(p.outer, style.Set(gap, style.Px(40)))
	p.lay()
	assert.InDelta(t, 48, p.inner.Box().W, 0.01)

	ui.SetStyled(p.outer, style.Set(gap, style.Px(50)))
	p.lay()
	assert.InDelta(t, 58, p.inner.Box().W, 0.01)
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

			assert.InDelta(t, want, p.inner.Box().W, 0.01)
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

	assert.InDelta(t, 60, p.inner.Box().W, 0.01)
}

func TestAPropertyRefusesAValueMadeOfAVariable(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(-20))

	p := newVariablePage(sheetOf(style.Rule(inner(), style.PaddingLeft(style.VarInto(gap, plus8)))))

	assert.Equal(t, "0px", p.computed(p.inner, "padding-left"))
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
