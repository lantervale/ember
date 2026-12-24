package css //nolint:testpackage // tests the unexported grammar and shorthand expansion

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAGapRuleListTakesValuesAndRepeats(t *testing.T) {
	valid := map[string][]string{
		"rule-width": {"10px", "repeat(4, thin)", "10px, 15px", "repeat(3, 10px), repeat(4, 15px)",
			"repeat(auto, 10px, 20px), 30px", "10px, repeat(auto, 20px, 30px), repeat(4, thin, 50px, 60px)",
			"repeat(calc(5 + 3), 10px)"},
		"row-rule-style": {"dashed", "repeat(auto, dotted, solid, inset)", "inset, repeat(3, ridge), none"},
		"column-rule-color": {"red", "repeat(3, red, green, blue)",
			"blue, repeat(auto, red, green), repeat(4, blue, red, green)"},
	}
	for name, values := range valid {
		for _, value := range values {
			assert.NoError(t, validate(name, componentsOf(value)), "%s: %s", name, value)
		}
	}
	invalid := map[string][]string{
		"rule-width": {"auto", "thin medium thick", "repeat(auto, thin 10px thick)", "repeat(0, 10px, 20px)",
			"repeat(-1, 10px, thin)", "repeat(auto, 10px), thin, repeat(auto, thick)", "repeat(2, -20px)", "30%",
			"repeat(4)", "10px,"},
		"row-rule-color": {"red blue green", "repeat(auto, red), red, repeat(auto, blue)"},
	}
	for name, values := range invalid {
		for _, value := range values {
			assert.Error(t, validate(name, componentsOf(value)), "%s: %s", name, value)
		}
	}
}

func TestAGapRuleShorthandSplitsIntoLists(t *testing.T) {
	cases := []struct {
		name, src string
		want      map[string]string
	}{
		{"column-rule", "5px solid red",
			map[string]string{"column-rule-width": "5px", "column-rule-style": "solid", "column-rule-color": "red"}},
		{"row-rule", "blue 10px",
			map[string]string{"row-rule-width": "10px", "row-rule-style": "none", "row-rule-color": "blue"}},
		{"column-rule", "repeat(auto, blue 6px, 5px solid red)",
			map[string]string{"column-rule-width": "repeat(auto, 6px, 5px)",
				"column-rule-style": "repeat(auto, none, solid)", "column-rule-color": "repeat(auto, blue, red)"}},
		{"rule", "5px double salmon, repeat(4, 5px ridge red)",
			map[string]string{"column-rule-width": "5px, repeat(4, 5px)",
				"row-rule-style": "double, repeat(4, ridge)", "row-rule-color": "salmon, repeat(4, red)"}},
		{"rule-width", "thin, repeat(2, 4px)",
			map[string]string{"column-rule-width": "thin, repeat(2, 4px)", "row-rule-width": "thin, repeat(2, 4px)"}},
	}
	for _, c := range cases {
		out, err := expand(c.name, items(componentsOf(c.src)))
		if !assert.NoError(t, err, "%s: %s", c.name, c.src) {
			continue
		}
		for long, want := range c.want {
			assert.Equal(t, want, listText(out[long]), "%s: %s → %s", c.name, c.src, long)
		}
	}
	for _, bad := range []string{"auto", "red 5px solid red", "repeat(auto, red 5px green ridge)",
		"repeat(auto, 5px solid red), 5px solid red, repeat(auto, 5px solid red)", "repeat(0, 5px red)",
		"repeat(auto, )", "repeat()"} {
		_, err := expand("rule", items(componentsOf(bad)))
		assert.Error(t, err, "rule: %s", bad)
	}
}

func TestARuleIsDrawnWithItsListsFirstValue(t *testing.T) {
	d := el(dom.Div, "d")
	root := page(d)
	cascade.Compute(root, []*Sheet{sheet(t, `#d {
  column-rule: repeat(2, 4px dotted red, 1px solid blue), 9px dashed green;
  row-rule-width: 2px, 6px; row-rule-style: repeat(auto, double); row-rule-color: #00f;
}`)})
	s := styleOf(d)
	assert.InDelta(t, 4, s.ColumnRuleWidth, 0.01)
	assert.Equal(t, computed.BorderDotted, s.ColumnRuleStyle)
	assert.InDelta(t, 2, s.RowRuleWidth, 0.01)
	assert.Equal(t, computed.BorderDouble, s.RowRuleStyle)
	assert.InDelta(t, 1, s.RowRuleColor.B, 0.01)
}

// listText is a list as a computed value writes it: its items apart, a
// comma against the item before it.
func listText(v []Component) string {
	var b strings.Builder
	for i, c := range items(v) {
		if i > 0 && c.Kind != Comma {
			b.WriteByte(' ')
		}
		b.WriteString(c.String())
	}
	return b.String()
}

func TestWhereARuleIsCutAndBesideWhichItemsItShows(t *testing.T) {
	for name, values := range map[string][]string{
		"rule-break":            {"none", "normal", "intersection"},
		"row-rule-break":        {"intersection"},
		"rule-visibility-items": {"all", "around", "between", "normal"},
		"rule-overlap":          {"row-over-column", "column-over-row"},
	} {
		for _, value := range values {
			assert.NoError(t, validate(name, componentsOf(value)), "%s: %s", name, value)
		}
	}
	for name, values := range map[string][]string{
		"rule-break":                   {"auto", "true", "10px", "default"},
		"column-rule-visibility-items": {"none", "all around"},
		"rule-overlap":                 {"auto", "none", "10px"},
	} {
		for _, value := range values {
			assert.Error(t, validate(name, componentsOf(value)), "%s: %s", name, value)
		}
	}

	d := el(dom.Div, "d")
	root := page(d)
	cascade.Compute(root, []*Sheet{sheet(t, `#d {
  rule-break: intersection; row-rule-break: none;
  rule-visibility-items: around; column-rule-visibility-items: between;
  rule-overlap: column-over-row;
}`)})
	s := styleOf(d)
	assert.Equal(t, computed.RuleBreakIntersection, s.ColumnRuleBreak)
	assert.Equal(t, computed.RuleBreakNone, s.RowRuleBreak)
	assert.Equal(t, computed.RuleItemsBetween, s.ColumnRuleItems)
	assert.Equal(t, computed.RuleItemsAround, s.RowRuleItems)
	assert.True(t, s.ColumnOverRow)
}
