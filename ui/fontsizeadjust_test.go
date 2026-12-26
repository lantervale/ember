package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedSizeAdjust(t *testing.T, sheet string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "font-size-adjust")

	return value
}

func TestAFontSizeAdjustComputesAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ declared, want string }{
		{"none", "none"},
		{"0.5", "0.5"},
		{"ex-height 0.5", "0.5"},
		{"cap-height 0.8", "cap-height 0.8"},
		{"ic-height calc(0.5 + 1)", "ic-height 1.5"},
		{"cap-height calc(-0.5)", "cap-height 0"},
		{"cap-height -1", "none"},
		{"ex-height cap-height 1", "none"},
	} {
		sheet := "div { font-size-adjust: " + c.declared + " }"

		got := computedSizeAdjust(t, sheet)

		assert.Equal(t, c.want, got, c.declared)
	}
}

func TestAFontSizeAdjustFromTheFontIsItsMetricOverItsSize(t *testing.T) {
	sheet := "div { font-size: 20px; font-size-adjust: cap-height from-font }"

	got := computedSizeAdjust(t, sheet)

	assert.NotEqual(t, "cap-height 0", got)
	assert.Contains(t, got, "cap-height 0.")
}

func TestAFontSizeAdjustInterpolatesAndAddsInOneMetric(t *testing.T) {
	moving := "@keyframes adjust { from { font-size-adjust: 1 } to { font-size-adjust: 2 } }\n" +
		"div { animation: adjust 100s linear -30s }"
	added := "@keyframes more { to { font-size-adjust: 2; animation-composition: add } }\n" +
		"div { font-size-adjust: 0.5; animation: more 100s linear -100s forwards }"
	flipped := "@keyframes other { from { font-size-adjust: 1 } to { font-size-adjust: cap-height 2 } }\n" +
		"div { animation: other 100s linear -30s }"

	assert.Equal(t, "1.3", computedSizeAdjust(t, moving), "30% of the way")
	assert.Equal(t, "2.5", computedSizeAdjust(t, added), "2 added to 0.5")
	assert.Equal(t, "1", computedSizeAdjust(t, flipped), "two metrics flip halfway")
}
