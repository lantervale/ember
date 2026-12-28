package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedStretch(t *testing.T, sheet string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "font-stretch")

	return value
}

func TestFontStretchComputesToAPercentage(t *testing.T) {
	for declared, want := range map[string]string{
		"semi-condensed":    "87.5%",
		"normal":            "100%",
		"234.5%":            "234.5%",
		"calc(100% + 100%)": "200%",
		"calc(-100%)":       "0%",
	} {
		sheet := "div { font-stretch: " + declared + " }"

		assert.Equal(t, want, computedStretch(t, sheet), declared)
	}
}

func TestFontStretchMovesAsAPercentage(t *testing.T) {
	sheet := "@keyframes s { from { font-stretch: 100% } to { font-stretch: 200% } }\n" +
		"div { animation: s 100s linear -30s }"

	assert.Equal(t, "130%", computedStretch(t, sheet))
}
