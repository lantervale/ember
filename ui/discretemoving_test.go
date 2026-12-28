package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// flippedAt is the longhand name at progress at through an animation from
// its initial value to value, 100s long.
func flippedAt(t *testing.T, name, value, delay string) string {
	t.Helper()
	sheet := "@keyframes flip { from { " + name + ": initial } to { " + name + ": " + value + " } }\n" +
		"div { animation: flip 100s linear " + delay + " }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	got, _ := css.ComputedValue(d, box, name)
	return got
}

func TestADiscreteLonghandIsTheValueItFlipsTo(t *testing.T) {
	cases := []struct{ name, value, before, after string }{
		{"align-items", "baseline", "normal", "baseline"},
		{"align-self", "safe end", "auto", "safe end"},
		{"justify-items", "self-start", "normal", "self-start"},
		{"flex-direction", "column-reverse", "row", "column-reverse"},
		{"flex-wrap", "wrap", "nowrap", "wrap"},
		{"column-fill", "auto", "balance", "auto"},
		{"column-span", "all", "none", "all"},
		{"column-rule-style", "dotted", "none", "dotted"},
		{"grid-auto-flow", "column", "row", "column"},
		{"grid-auto-columns", "123px", "auto", "123px"},
		{"grid-row-start", "123", "auto", "123"},
		{"grid-column-end", "span 2 a", "auto", "span 2 a"},
	}
	for _, c := range cases {
		before := flippedAt(t, c.name, c.value, "-40s")
		after := flippedAt(t, c.name, c.value, "-60s")

		assert.Equal(t, c.before, before, "%s before halfway", c.name)
		assert.Equal(t, c.after, after, "%s from halfway", c.name)
	}
}
