package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// columnDeclarations are a text in columns, by the text of each.
func columnDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"column-count: 3":       style.ColumnCount(3),
		"column-count: auto":    style.ColumnCount(style.ColumnCountAuto),
		"column-count: inherit": style.ColumnCount(style.Inherit),

		"column-width: 240px":   style.ColumnWidth(style.Px(240)),
		"column-width: 12em":    style.ColumnWidth(style.Em(12)),
		"column-width: 0px":     style.ColumnWidth(style.Px(0)),
		"column-width: auto":    style.ColumnWidth(style.Auto),
		"column-width: initial": style.ColumnWidth(style.Initial),

		"column-rule-width: 2px":     style.ColumnRuleWidth(style.Px(2)),
		"column-rule-width: 0.5em":   style.ColumnRuleWidth(style.Em(0.5)),
		"column-rule-width: thin":    style.ColumnRuleWidth(style.BorderThin),
		"column-rule-width: medium":  style.ColumnRuleWidth(style.BorderMedium),
		"column-rule-width: thick":   style.ColumnRuleWidth(style.BorderThick),
		"column-rule-width: inherit": style.ColumnRuleWidth(style.Inherit),

		"column-rule-style: none":   style.ColumnRuleStyle(style.BorderNone),
		"column-rule-style: solid":  style.ColumnRuleStyle(style.BorderSolid),
		"column-rule-style: dashed": style.ColumnRuleStyle(style.BorderDashed),
		"column-rule-style: dotted": style.ColumnRuleStyle(style.BorderDotted),
		"column-rule-style: double": style.ColumnRuleStyle(style.BorderDouble),
		"column-rule-style: groove": style.ColumnRuleStyle(style.BorderGroove),
		"column-rule-style: ridge":  style.ColumnRuleStyle(style.BorderRidge),
		"column-rule-style: inset":  style.ColumnRuleStyle(style.BorderInset),
		"column-rule-style: outset": style.ColumnRuleStyle(style.BorderOutset),
		"column-rule-style: unset":  style.ColumnRuleStyle(style.Unset),

		"column-rule-color: rgb(241, 90, 43)": style.ColumnRuleColor(style.RGB(241, 90, 43)),
		"column-rule-color: currentcolor":     style.ColumnRuleColor(style.CurrentColor),
		"column-rule-color: inherit":          style.ColumnRuleColor(style.Inherit),

		"break-inside: auto":    style.BreakInside(style.BreakInsideAuto),
		"break-inside: avoid":   style.BreakInside(style.BreakInsideAvoid),
		"break-inside: initial": style.BreakInside(style.Initial),
	}
}

func TestATextInColumnsWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, columnDeclarations())
}

// A hidden line between columns is none: it draws nothing, and no other line meets it.
func TestAHiddenLineBetweenColumnsIsNone(t *testing.T) {
	t.Parallel()
	hidden := style.ColumnRuleStyle(style.BorderHidden)

	sheet, refused := cascade.SheetOf("item", style.Rule(selector.Tag("p"), hidden))

	assert.Empty(t, refused)
	assert.Equal(t, "none", computedUnder(sheet, "column-rule-style"))
}

// refusedColumns are values the types let these properties be given that CSS has no
// text for, by a text CSS refuses in their place.
func refusedColumns() map[string]style.Declaration {
	unknown := style.BorderSolid
	unknown.Style = 200

	outlines := style.BorderSolid
	outlines.Style = style.OutlineAuto

	return map[string]style.Declaration{
		"column-count: 0":                style.ColumnCount(0),
		"column-count: -2":               style.ColumnCount(-2),
		"column-width: -1px":             style.ColumnWidth(style.Px(-1)),
		"column-width: 50%":              style.ColumnWidth(style.Percent(50)),
		"column-width: max-content":      style.ColumnWidth(style.MaxContent),
		"column-rule-width: -1px":        style.ColumnRuleWidth(style.Px(-1)),
		"column-rule-width: 10%":         style.ColumnRuleWidth(style.Percent(10)),
		"column-rule-width: auto":        style.ColumnRuleWidth(style.Auto),
		"column-rule-width: max-content": style.ColumnRuleWidth(style.MaxContent),
		"column-rule-style: 200":         style.ColumnRuleStyle(unknown),
		"column-rule-style: auto":        style.ColumnRuleStyle(outlines),
	}
}

func TestASheetDropsFromGoTheColumnsATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedColumns() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
