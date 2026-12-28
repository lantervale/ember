package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedBaseline(t *testing.T, sheet, property string) string {
	t.Helper()
	parent := html.Div()
	box := html.Span()
	parent.Append(box)
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(parent)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, property)

	return value
}

func TestBaselinePropertiesComputeAsChromeWritesThem(t *testing.T) {
	for _, c := range []struct{ property, declared, want string }{
		{"alignment-baseline", "", "baseline"},
		{"alignment-baseline", "Central", "central"},
		{"dominant-baseline", "", "auto"},
		{"dominant-baseline", "hanging", "hanging"},
		{"baseline-source", "", "auto"},
		{"baseline-source", "last", "last"},
		{"baseline-shift", "", "0px"},
		{"baseline-shift", "20%", "20%"},
		{"baseline-shift", "calc(10px - 0.5em)", "2px"},
		{"baseline-shift", "super", "super"},
	} {
		sheet := "span { font-size: 16px; " + c.property + ": " + c.declared + " }"
		if c.declared == "" {
			sheet = "span {}"
		}

		got := computedBaseline(t, sheet, c.property)

		assert.Equal(t, c.want, got, c.property+": "+c.declared)
	}
}

func TestBaselinePropertiesRefuseWhatTheirGrammarsDont(t *testing.T) {
	for property, declared := range map[string]string{
		"alignment-baseline": "auto",
		"dominant-baseline":  "normal",
		"baseline-source":    "3px",
		"baseline-shift":     "5",
	} {
		sheet := "span { " + property + ": " + declared + " }"
		initial := computedBaseline(t, "span {}", property)

		assert.Equal(t, initial, computedBaseline(t, sheet, property), property+": "+declared)
	}
}

func TestDominantBaselineIsInherited(t *testing.T) {
	sheet := "div { dominant-baseline: central; alignment-baseline: middle }"

	assert.Equal(t, "central", computedBaseline(t, sheet, "dominant-baseline"))
	assert.Equal(t, "baseline", computedBaseline(t, sheet, "alignment-baseline"))
}

func TestBaselineShiftMovesAndAddsAsALength(t *testing.T) {
	moving := "@keyframes s { from { baseline-shift: 100px } to { baseline-shift: 200px } }\n" +
		"span { animation: s 100s linear -50s }"
	added := "@keyframes a { from { baseline-shift: 100px } to { baseline-shift: 200px } }\n" +
		"span { baseline-shift: 50px; animation: a 100s linear -50s; animation-composition: add }"
	word := "@keyframes w { from { baseline-shift: sub } to { baseline-shift: 200px } }\n" +
		"span { animation: w 100s linear -30s }"

	assert.Equal(t, "150px", computedBaseline(t, moving, "baseline-shift"))
	assert.Equal(t, "200px", computedBaseline(t, added, "baseline-shift"))
	assert.Equal(t, "sub", computedBaseline(t, word, "baseline-shift"))
}
