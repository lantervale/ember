package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

func TestABorderWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"border-top-width: thin":            style.BorderTopWidth(style.LineThin),
		"border-right-width: medium":        style.BorderRightWidth(style.LineMedium),
		"border-bottom-width: thick":        style.BorderBottomWidth(style.LineThick),
		"border-left-width: 0.5em":          style.BorderLeftWidth(style.LineOf(style.Em(0.5))),
		"border-top-width: inherit":         style.BorderTopWidth(style.Inherit),
		"border-top-style: none":            style.BorderTopStyle(style.LineNone),
		"border-right-style: hidden":        style.BorderRightStyle(style.LineHidden),
		"border-bottom-style: solid":        style.BorderBottomStyle(style.LineSolid),
		"border-left-style: dashed":         style.BorderLeftStyle(style.LineDashed),
		"border-top-style: dotted":          style.BorderTopStyle(style.LineDotted),
		"border-top-style: double":          style.BorderTopStyle(style.LineDouble),
		"border-top-style: groove":          style.BorderTopStyle(style.LineGroove),
		"border-top-style: ridge":           style.BorderTopStyle(style.LineRidge),
		"border-top-style: inset":           style.BorderTopStyle(style.LineInset),
		"border-top-style: outset":          style.BorderTopStyle(style.LineOutset),
		"border-top-color: currentcolor":    style.BorderTopColor(style.CurrentColor),
		"border-right-color: rgb(1, 2, 3)":  style.BorderRightColor(style.RGB(1, 2, 3)),
		"border-bottom-color: rgb(1, 2, 3)": style.BorderBottomColor(style.RGB(1, 2, 3)),
		"border-left-color: inherit":        style.BorderLeftColor(style.Inherit),
	})
}

func TestTheBordersOfATableWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"border-collapse: collapse": style.BorderCollapse(style.BordersCollapsed),
		"border-collapse: separate": style.BorderCollapse(style.BordersSeparate),
		"border-collapse: inherit":  style.BorderCollapse(style.Inherit),
		"border-spacing: 4px":       style.BorderSpacing(style.SpacingOf(style.Px(4))),
		"border-spacing: 4px 1em":   style.BorderSpacing(style.SpacingXY(style.Px(4), style.Em(1))),
		"border-spacing: inherit":   style.BorderSpacing(style.Inherit),
	})
}
