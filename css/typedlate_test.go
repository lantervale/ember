package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// settledTo is a value settled to value on every element.
func settledTo[Specified any](value Specified) *style.Late[Specified] {
	return &style.Late[Specified]{
		For: func(style.Element) (style.Value[Specified], bool) {
			return style.Value[Specified]{Specified: value}, true
		},
	}
}

func TestALateColourOrSizeWrittenInGoIsSettledOnTheElement(t *testing.T) {
	t.Parallel()
	red := style.RGB(255, 0, 0)
	wide := style.Px(6)
	two := values.Num(2)
	bold := style.WeightBold
	cast := []style.Shadow{{Blur: wide, Color: red}}
	pre := style.WhiteSpacePre
	faint := values.Num(0.5)
	raised := style.ZIndexPlace{N: values.Whole{Plain: true, Num: 3}}
	item := selector.Class("item")

	for name, c := range map[string]struct {
		late, plain style.Setting
	}{
		"color":            {style.Color(settledTo(red)), style.Color(red)},
		"background-color": {style.BackgroundColor(settledTo(red)), style.BackgroundColor(red)},
		"padding":          {style.Padding(settledTo(wide)), style.Padding(wide)},
		"margin":           {style.Margin(settledTo(wide)), style.Margin(wide)},
		"gap":              {style.Gap(settledTo(wide)), style.Gap(wide)},
		"min-width":        {style.MinWidth(settledTo(wide)), style.MinWidth(wide)},
		"inset":            {style.Inset(settledTo(wide)), style.Inset(wide)},
		"font-size":        {style.FontSize(settledTo(wide)), style.FontSize(wide)},
		"flex-grow":        {style.FlexGrow(settledTo(two)), style.FlexGrow(2)},
		"border-width":     {style.BorderWidth(settledTo(wide)), style.BorderWidth(wide)},
		"border-spacing":   {style.BorderSpacing(settledTo(wide)), style.BorderSpacing(wide)},
		"font-weight":      {style.FontWeight(settledTo(bold)), style.FontWeight(bold)},
		"white-space":      {style.WhiteSpace(settledTo(pre)), style.WhiteSpace(pre)},
		"box-shadow":       {style.BoxShadow(settledTo(cast)), style.BoxShadow(cast)},
		"border-radius":    {style.BorderRadius(settledTo(wide)), style.BorderRadius(wide)},
		"grid-column-end":  {style.GridColumnEnd(settledTo(style.Span(2))), style.GridColumnEnd(style.Span(2))},
		"grid-template-rows": {
			style.GridTemplateRows(settledTo(style.Repeat(2, style.Fr(1)))),
			style.GridTemplateRows(style.Repeat(2, style.Fr(1))),
		},
		"max-width": {style.MaxWidth(settledTo(wide)), style.MaxWidth(wide)},
		"border-collapse": {
			style.BorderCollapse(settledTo(style.BorderCollapsed)),
			style.BorderCollapse(style.BorderCollapsed),
		},
		"text-overflow": {
			style.TextOverflow(settledTo(style.TextOverflowEllipsis)),
			style.TextOverflow(style.TextOverflowEllipsis),
		},
		"caret-color": {style.CaretColor(settledTo(red)), style.CaretColor(red)},
		"opacity":     {style.Opacity(settledTo(faint)), style.Opacity(0.5)},
		"z-index":     {style.ZIndex(settledTo(raised)), style.ZIndex(3)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			late, warns := cascade.SheetOf("late", style.Rule(item, c.late))
			require.Empty(t, warns)
			plain, warns := cascade.SheetOf("plain", style.Rule(item, c.plain))
			require.Empty(t, warns)

			assert.Equal(t, boxUnder(t, plain), boxUnder(t, late))
			assert.NotEqual(t, boxUnder(t), boxUnder(t, late))
		})
	}
}
