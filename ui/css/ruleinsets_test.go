package css //nolint:testpackage // tests the unexported grammar and shorthand expansion

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestARuleInsetShorthandSetsCapsThenJunctions(t *testing.T) {
	cases := []struct {
		name, src string
		want      map[string]string
	}{
		{"column-rule-inset", "10px", map[string]string{"column-rule-inset-cap-start": "10px",
			"column-rule-inset-cap-end": "10px", "column-rule-inset-junction-start": "10px",
			"column-rule-inset-junction-end": "10px"}},
		{"row-rule-inset", "10px 20px / 30px", map[string]string{"row-rule-inset-cap-start": "10px",
			"row-rule-inset-cap-end": "20px", "row-rule-inset-junction-start": "30px",
			"row-rule-inset-junction-end": "30px"}},
		{"column-rule-inset", "10px / 20px 30px", map[string]string{"column-rule-inset-cap-end": "10px",
			"column-rule-inset-junction-start": "20px", "column-rule-inset-junction-end": "30px"}},
		{"row-rule-inset-cap", "-20px 5%", map[string]string{"row-rule-inset-cap-start": "-20px",
			"row-rule-inset-cap-end": "5%"}},
		{"column-rule-inset-start", "overlap-join", map[string]string{
			"column-rule-inset-cap-start": "overlap-join", "column-rule-inset-junction-start": "overlap-join"}},
		{"rule-inset-junction", "1px 2px", map[string]string{"column-rule-inset-junction-start": "1px",
			"row-rule-inset-junction-end": "2px"}},
		{"rule-inset", "overlap-join 10px / 4px", map[string]string{"column-rule-inset-cap-start": "overlap-join",
			"row-rule-inset-cap-end": "10px", "row-rule-inset-junction-start": "4px"}},
	}
	for _, c := range cases {
		got := expanded(t, c.name, c.src)
		for long, want := range c.want {
			assert.Equal(t, want, got[long], "%s: %s → %s", c.name, c.src, long)
		}
	}
	invalid := map[string][]string{
		"rule-inset": {"auto", "none", "10", "10px 20px 10px 20px 20px", "10px / 20px / 10px", "/ 10px 20px",
			"10px 10px 20px", "10% / 10px 10px 20px", "overlap-join garbage", "overlap-join 10px 20px"},
		"column-rule-inset-cap": {"10px blue", "overlap-join 10px 20px"},
		"row-rule-inset-end":    {"10px 20px"},
	}
	for name, values := range invalid {
		for _, value := range values {
			_, err := expand(name, items(componentsOf(value)))
			assert.Error(t, err, "%s: %s", name, value)
		}
	}
	assert.Error(t, validate("row-rule-inset-cap-start", componentsOf("auto")))
}

func TestARuleInsetComputesToALengthOrOverlapJoin(t *testing.T) {
	d := el(dom.Div, "d")
	root := page(d)
	cascade.Compute(root, []*Sheet{sheet(t, `#d { font-size: 10px; column-rule-inset: 2em 30% / overlap-join; }`)})
	s := styleOf(d)
	assert.Equal(t, computed.Px(20), s.ColumnRuleInsets.CapStart.Length)
	assert.Equal(t, "30%", ruleInsetText(s.ColumnRuleInsets.CapEnd))
	assert.True(t, s.ColumnRuleInsets.JunctionEnd.OverlapJoin)
	noInset := computed.RuleInset{Length: computed.Px(0)}
	initial := computed.RuleInsets{CapStart: noInset, CapEnd: noInset, JunctionStart: noInset, JunctionEnd: noInset}
	assert.Equal(t, initial, s.RowRuleInsets, "the row rules keep their initial 0px")
}
