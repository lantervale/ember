package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// halfwayText is the longhand name halfway through an animation from
// one value to another, with what the div's own style says beside.
func halfwayText(t *testing.T, name, from, to, own string) string {
	t.Helper()
	sheet := "@keyframes move { from { " + name + ": " + from + " } to { " + name + ": " + to + " } }\n" +
		"div { animation: move 100s linear -50s; " + own + " }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, name)
	return value
}

func TestTabSizeAndVerticalAlignAreTheirMovingValues(t *testing.T) {
	assert.Equal(t, "6", halfwayText(t, "tab-size", "4", "8", ""))
	assert.Equal(t, "15px", halfwayText(t, "tab-size", "10px", "20px", ""))
	assert.Equal(t, "15px", halfwayText(t, "vertical-align", "10px", "20px", ""))
}

func TestAVerticalAlignAddsUp(t *testing.T) {
	got := halfwayText(t, "vertical-align", "100px", "200px",
		"vertical-align: 50px; animation-composition: add")

	assert.Equal(t, "200px", got, "50px under halfway from 100px to 200px")
}
