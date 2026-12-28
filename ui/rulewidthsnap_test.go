package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// movingValue is property at a share of an animation from one value to another, on a box of
// style.
func movingValue(t *testing.T, property, from, to, share, style string) string {
	t.Helper()
	sheet := "@keyframes move { from { " + property + ": " + from + " } to { " + property + ": " + to + " } }\n" +
		"div { " + style + "; animation: move 100s linear calc(-100s * " + share + ") }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, property)
	return value
}

// A gap rule's width is cut to whole pixels, with a style or not, as Chrome 158's. A moving
// one thinner than a pixel is 0 there, and 1 here where the rule has a style.
func TestAMovingRuleWidthIsCutToWholePixels(t *testing.T) {
	for _, style := range []string{"", "row-rule-style: solid; column-rule-style: solid"} {
		for _, property := range []string{"row-rule-width", "column-rule-width"} {
			at := func(from, to, share string) string { return movingValue(t, property, from, to, share, style) }

			assert.Equal(t, "7px", at("5px", "10px", "0.5"), "%s, %s", property, style)
			assert.Equal(t, "8px", at("5px", "15px", "0.3"), "%s, %s: a hair under eight", property, style)
			assert.Equal(t, "0px, 7px", at("0px, 5px", "1px, 10px", "0.5"), "%s, %s", property, style)
		}
	}
}

func TestAStillRuleWidthIsAtLeastAPixel(t *testing.T) {
	for declared, want := range map[string]string{
		"0":                "0px",
		"0, 2px":           "0px, 2px",
		"repeat(auto, 0)":  "repeat(auto, 0px)",
		"0.4px":            "1px",
		"7.5px":            "7px",
		"1.6px, 0.4px":     "1px, 1px",
		"1.9999px":         "1px",
		"0.1em":            "1px",
		"0.05em":           "1px",
		"2.2pt":            "2px",
		"1.3vw":            "10px",
		"calc(1em / 9)":    "1px",
		"calc(2px * 0)":    "0px",
		"repeat(2, 2.5pt)": "repeat(2, 3px)",
	} {
		box := html.Div(css.Style("row-rule-width: " + declared))
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		value, _ := css.ComputedValue(d, box, "row-rule-width")

		assert.Equal(t, want, value, declared)
	}
}

// outline-offset is cut as a border's width is, on either side of the edge.
func TestAnOutlineOffsetIsCutToWholePixels(t *testing.T) {
	for declared, want := range map[string]string{
		"0": "0px", "0.1px": "1px", "-0.1px": "-1px", "0.5px": "1px", "1.25px": "1px", "-1.75px": "-1px",
		"2.75px": "2px", "calc(1px + 0.6px)": "1px", "0.1em": "1px",
	} {
		box := html.Div(css.Style("font-size: 16px; outline-offset: " + declared))
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		value, _ := css.ComputedValue(d, box, "outline-offset")

		assert.Equal(t, want, value, declared)
	}

	at := func(from, to, share string) string { return movingValue(t, "outline-offset", from, to, share, "") }
	assert.Equal(t, "1px", at("0px", "1px", "0.3"))
	assert.Equal(t, "-1px", at("0px", "-1px", "0.3"))
	assert.Equal(t, "3px", at("2px", "4px", "0.7"))
	assert.Equal(t, "1px", at("-5px", "15px", "0.3"))
}

// A keyword does not move by degrees: it holds for the first half, whatever the sheet declares.
func TestAMovingFlexBasisReadsItsKeyword(t *testing.T) {
	const declared = "flex-basis: 1%"
	for _, word := range []string{"auto", "min-content", "fit-content", "stretch"} {
		assert.Equal(t, word, movingValue(t, "flex-basis", word, "2%", "0.3", declared), word)
		assert.Equal(t, "2%", movingValue(t, "flex-basis", word, "2%", "0.6", declared), word)
		assert.Equal(t, word, movingValue(t, "flex-basis", "2%", word, "0.6", declared), word)
	}
}
