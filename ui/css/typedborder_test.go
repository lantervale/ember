package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestASheetDropsASpacingWithOneSizeItDoesNotTake(t *testing.T) {
	t.Parallel()

	for said, spacing := range map[string]style.Declaration{
		"border-spacing does not take -1px 4px": style.BorderSpacingXY(style.Px(-1), style.Px(4)),
		"border-spacing does not take 4px 10%":  style.BorderSpacingXY(style.Px(4), style.Percent(10)),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := css.SheetOf("sheet", style.Rule(selector.Any(), spacing))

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
