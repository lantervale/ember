package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A grid line or a column count given as a math function of numbers computes to the
// nearest integer, a span of less than 1 to 1, as Chrome computes them, written as
// getComputedStyle does: span, the number, then the name.
func TestAGridLineOrAColumnCountComputesItsMathFunction(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"grid-row-start", "calc(10) -a-", "10 -a-"},
		{"grid-row-start", "calc(1.1) -a-", "1 -a-"},
		{"grid-row-start", "span calc(-1)", "span 1"},
		{"grid-row-start", "span calc(3) a", "span 3 a"},
		{"grid-column-end", "a span", "span a"},
		{"column-count", "calc(1 + 234)", "235"},
		{"column-count", "calc(0.2)", "1"},
		{"column-count", "auto", "auto"},
	}
	for _, c := range cases {
		t.Run(c.name+" "+c.value, func(t *testing.T) {
			box := html.Div()
			d := usual.Document()
			d.Body().Append(box)
			d.Layout(geom.V2(800, 600))

			css.SetStyle(box, c.name+": "+c.value)
			got, _ := css.ComputedValue(d, box, c.name)

			assert.Equal(t, c.want, got)
		})
	}
}
