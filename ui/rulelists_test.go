package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// halfwayRule is the value of the gap rule longhand name halfway through
// an animation from one list to another.
func halfwayRule(t *testing.T, name, from, to string) string {
	t.Helper()
	sheet := "@keyframes move { from { " + name + ": " + from + " } to { " + name + ": " + to + " } }\n" +
		"div { column-rule-style: solid; row-rule-style: solid; animation: move 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, name)
	return value
}

func TestGapRuleListsMoveValueByValue(t *testing.T) {
	cases := []struct{ name, from, to, want, why string }{
		{"row-rule-width", "10px", "40px", "25px", "one value each"},
		{"row-rule-width", "10px, repeat(2, 20px)", "30px", "20px, 25px, 25px",
			"the repeat written out, the shorter list repeated"},
		{"column-rule-width", "repeat(2, 20px)", "repeat(1, 30px, 40px)", "25px, 30px",
			"both written out"},
		{"column-rule-width", "repeat(auto, 20px)", "repeat(auto, 30px, 40px)", "repeat(auto, 25px, 30px)",
			"the auto repeats to their least common multiple"},
		{"column-rule-width", "10px, repeat(auto, 20px), 30px", "20px, repeat(auto, 40px), 50px",
			"15px, repeat(auto, 30px), 40px", "as many values round the auto repeats"},
		{"column-rule-width", "20px, repeat(auto, 20px)", "30px, 30px, repeat(auto, 30px)",
			"30px, 30px, repeat(auto, 30px)", "not as many before the auto repeats: it flips"},
		{"column-rule-width", "repeat(auto, 20px)", "20px", "20px", "an auto repeat and none: it flips"},
		{"row-rule-color", "red, blue", "blue, red", "#800080, #800080", "colours too"},
	}
	for _, c := range cases {
		got := halfwayRule(t, c.name, c.from, c.to)

		assert.Equal(t, c.want, got, "%s from %s to %s: %s", c.name, c.from, c.to, c.why)
	}
}
