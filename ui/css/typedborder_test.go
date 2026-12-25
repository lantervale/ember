package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestABorderWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"border-top-width: thin":            style.BorderTopWidth(style.BorderThin),
		"border-right-width: medium":        style.BorderRightWidth(style.BorderMedium),
		"border-bottom-width: thick":        style.BorderBottomWidth(style.BorderThick),
		"border-left-width: 0.5em":          style.BorderLeftWidth(style.Em(0.5)),
		"border-top-width: inherit":         style.BorderTopWidth(style.Inherit),
		"border-top-style: none":            style.BorderTopStyle(style.BorderNone),
		"border-right-style: hidden":        style.BorderRightStyle(style.BorderHidden),
		"border-bottom-style: solid":        style.BorderBottomStyle(style.BorderSolid),
		"border-left-style: dashed":         style.BorderLeftStyle(style.BorderDashed),
		"border-top-style: dotted":          style.BorderTopStyle(style.BorderDotted),
		"border-top-style: double":          style.BorderTopStyle(style.BorderDouble),
		"border-top-style: groove":          style.BorderTopStyle(style.BorderGroove),
		"border-top-style: ridge":           style.BorderTopStyle(style.BorderRidge),
		"border-top-style: inset":           style.BorderTopStyle(style.BorderInset),
		"border-top-style: outset":          style.BorderTopStyle(style.BorderOutset),
		"border-top-color: currentcolor":    style.BorderTopColor(style.CurrentColor),
		"border-right-color: rgb(1, 2, 3)":  style.BorderRightColor(style.RGB(1, 2, 3)),
		"border-bottom-color: rgb(1, 2, 3)": style.BorderBottomColor(style.RGB(1, 2, 3)),
		"border-left-color: inherit":        style.BorderLeftColor(style.Inherit),
	})
}

func TestTheBordersOfATableWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"border-collapse: collapse": style.BorderCollapse(style.BorderCollapsed),
		"border-collapse: separate": style.BorderCollapse(style.BorderSeparate),
		"border-collapse: inherit":  style.BorderCollapse(style.Inherit),
		"border-spacing: 4px":       style.BorderSpacing(style.Px(4)),
		"border-spacing: 4px 1em":   style.BorderSpacingXY(style.Px(4), style.Em(1)),
		"border-spacing: 0px":       style.BorderSpacing(style.Px(0)),
		"border-spacing: inherit":   style.BorderSpacing(style.Inherit),
	})
}

func TestAnOutlineWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"outline-width: 1.5px":        style.OutlineWidth(style.Px(1.5)),
		"outline-width: thick":        style.OutlineWidth(style.BorderThick),
		"outline-style: none":         style.OutlineStyle(style.OutlineNone),
		"outline-style: auto":         style.OutlineStyle(style.OutlineAuto),
		"outline-style: solid":        style.OutlineStyle(style.OutlineSolid),
		"outline-style: dashed":       style.OutlineStyle(style.OutlineDashed),
		"outline-style: dotted":       style.OutlineStyle(style.OutlineDotted),
		"outline-style: double":       style.OutlineStyle(style.OutlineDouble),
		"outline-style: groove":       style.OutlineStyle(style.OutlineGroove),
		"outline-style: ridge":        style.OutlineStyle(style.OutlineRidge),
		"outline-style: inset":        style.OutlineStyle(style.OutlineInset),
		"outline-style: outset":       style.OutlineStyle(style.OutlineOutset),
		"outline-color: rgb(1, 2, 3)": style.OutlineColor(style.RGB(1, 2, 3)),
		"outline-offset: -2px":        style.OutlineOffset(style.Px(-2)),
		"outline-offset: inherit":     style.OutlineOffset(style.Inherit),
	})
}

// A border or an outline in one call gives an element what its text does, over the
// border's picture an earlier rule gave it.
func TestABorderInOneCallIsTheOneOfItsText(t *testing.T) {
	t.Parallel()
	red := style.RGB(255, 0, 0)

	for text, typed := range map[string]style.Group{
		"border: 2px solid rgb(255, 0, 0)":        style.Border(style.Px(2), style.BorderSolid, red),
		"border: thin dashed":                     style.Border(style.BorderThin, style.BorderDashed, style.CurrentColor),
		"border-top: 2px solid rgb(255, 0, 0)":    style.BorderTop(style.Px(2), style.BorderSolid, red),
		"border-right: 2px solid rgb(255, 0, 0)":  style.BorderRight(style.Px(2), style.BorderSolid, red),
		"border-bottom: 2px solid rgb(255, 0, 0)": style.BorderBottom(style.Px(2), style.BorderSolid, red),
		"border-left: 2px solid rgb(255, 0, 0)":   style.BorderLeft(style.Px(2), style.BorderSolid, red),
		"outline: 2px solid rgb(255, 0, 0)":       style.Outline(style.Px(2), style.OutlineSolid, red),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			framed := ".item { border-image: url(frame.png) 30% fill / 2 / 3 round }"
			before, warns := css.Parse("before.css", framed)
			require.Empty(t, warns)
			written, warns := css.Parse("item.css", ".item { "+text+" }")
			require.Empty(t, warns)
			item, warns := cascade.SheetOf("item", style.Rule(selector.Class("item"), typed))
			require.Empty(t, warns)

			assert.Equal(t, boxUnder(t, before, written), boxUnder(t, before, item))
			assert.NotEqual(t, boxUnder(t, before), boxUnder(t, before, item))

			_, err := css.RuleText(style.Rule(selector.Class("item"), typed))
			require.NoError(t, err)
		})
	}
}

func TestASheetDropsASpacingWithOneSizeItDoesNotTake(t *testing.T) {
	t.Parallel()

	for said, spacing := range map[string]style.Declaration{
		"border-spacing does not take -1px 4px": style.BorderSpacingXY(style.Px(-1), style.Px(4)),
		"border-spacing does not take 4px 10%":  style.BorderSpacingXY(style.Px(4), style.Percent(10)),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), spacing))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}

func TestATextDropsASpacingBelowZero(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"border-spacing: -3px",
		"border-spacing: 3px -1em",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			kept, warns := css.ParseInline(text)

			assert.Empty(t, kept)
			assert.Len(t, warns, 1)
		})
	}
}

func TestATextDropsAHiddenOutline(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"outline-style: hidden",
		"outline: 2px hidden red",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			kept, warns := css.ParseInline(text)

			assert.Empty(t, kept)
			assert.Len(t, warns, 1)
		})
	}
}
