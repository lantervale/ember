package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// ruleWidthAt is row-rule-width halfway through an animation from one
// list of widths to another.
func ruleWidthAt(t *testing.T, from, to string) string {
	t.Helper()
	sheet := "@keyframes widen { from { row-rule-width: " + from + " } to { row-rule-width: " + to + " } }\n" +
		"div { row-rule-style: solid; animation: widen 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "row-rule-width")
	return value
}

func TestAMovingRuleWidthSnapsAsABorderWidth(t *testing.T) {
	assert.Equal(t, "7px", ruleWidthAt(t, "5px", "10px"), "7.5px towards zero")
	assert.Equal(t, "1px", ruleWidthAt(t, "0px", "1px"), "a width under one is one")
	assert.Equal(t, "1px, 7px", ruleWidthAt(t, "0px, 5px", "1px, 10px"), "each of a list")
}

func TestAMovingRuleWidthOfNoStyleIsNotSnapped(t *testing.T) {
	sheet := "@keyframes widen { from { column-rule-width: 5px } to { column-rule-width: 10px } }\n" +
		"div { animation: widen 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "column-rule-width")

	assert.Equal(t, "7.5px", value)
}
