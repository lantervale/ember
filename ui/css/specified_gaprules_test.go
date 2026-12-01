package css //nolint:testpackage // reads the package's specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGapRulesAreSpecifiedAsChromeSerializesThem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"column-rule", "5px solid red", "5px solid red"},
		{"column-rule", "solid 10px rgb(0, 0, 255)", "10px solid rgb(0, 0, 255)"},
		{"row-rule", "blue 6px", "6px blue"},
		{"rule", "currentcolor hidden medium", "hidden"},
		{"rule", "currentColor none medium", "medium"},
		{"rule", "double", "double"},
		{"column-rule", "repeat(3, 16px, thin dashed purple, 10px dotted)",
			"repeat(3, 16px, thin dashed purple, 10px dotted)"},
		{"row-rule", "repeat(auto, blue 6px), solid 1px", "repeat(auto, 6px blue), 1px solid"},
		{"rule", "thick, dashed, hotpink", "thick, dashed, hotpink"},
		{"column-rule", "INHERIT", "inherit"},
		{"column-rule-inset", "0", "0px"},
		{"row-rule-inset", "10px 20px", "10px 20px / 10px 20px"},
		{"rule-inset", "10px 20px / -5px", "10px 20px / -5px -5px"},
		{"rule-inset", "10px / 20px", "10px 10px / 20px 20px"},
		{"column-rule-inset", "overlap-join / 10px", "overlap-join overlap-join / 10px 10px"},
		{"rule-inset", "overlap-join overlap-join / overlap-join overlap-join", "overlap-join"},
		{"rule-inset-cap", "0", "0px"},
		{"column-rule-inset-junction", "5% 10%", "5% 10%"},
		{"row-rule-inset-start", "0", "0px"},
		{"rule-inset-end", "-20px", "-20px"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Specified(c.name, componentsOf(c.value)), "%s: %s", c.name, c.value)
	}
}
