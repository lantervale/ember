package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A gap, a column width, a rule width or a flex basis given as a calculation of lengths
// computes to its px, never under 0, as getComputedStyle reads it in Chrome; one with a
// percentage stays a calculation, and a keyword stays itself.
func TestASizeOfACalculationComputesToItsPixels(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"row-gap", "calc(10px - 0.5em)", "0px"},
		{"row-gap", "calc(10px + 0.5em)", "30px"},
		{"row-gap", "calc(20% + 10px)", "calc(20% + 10px)"},
		{"row-gap", "normal", "normal"},
		{"column-gap", "calc(10px - 0.5em)", "0px"},
		{"column-width", "calc(10px - 0.5em)", "0px"},
		{"column-width", "calc(10px + 0.5em)", "30px"},
		{"column-width", "auto", "auto"},
		{"column-rule-width", "calc(10px - 0.5em)", "0px"},
		{"column-rule-width", "calc(10px + 0.5em)", "30px"},
		{"column-rule-width", "repeat(5, 10px, calc(10px + 0.5em))", "repeat(5, 10px, 30px)"},
		{"row-rule-width", "thin", "1px"},
		{"row-rule-width", "thin, calc(10px + 0.5em)", "1px, 30px"},
		{"flex-basis", "calc(10px - 0.5em)", "0px"},
		{"flex-basis", "calc(10px + 0.5em)", "30px"},
		{"flex-basis", "calc(10% + 0px)", "10%"},
		{"flex-basis", "calc(0% + 10px)", "calc(0% + 10px)"},
		{"flex-basis", "content", "content"},
		{"flex-basis", "auto", "auto"},
	}
	for _, c := range cases {
		t.Run(c.name+" "+c.value, func(t *testing.T) {
			box := html.Div()
			d := usual.Document()
			d.Body().Append(box)
			d.Layout(geom.V2(800, 600))

			css.SetStyle(box, "font-size: 40px; "+c.name+": "+c.value)
			got, _ := css.ComputedValue(d, box, c.name)

			assert.Equal(t, c.want, got)
		})
	}
}
