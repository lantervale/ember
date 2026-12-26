package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// stretchedWidth is the border-box width of an absolutely positioned box
// of width 0, min-width stretch, margins 2px and 3px, in a 50px wide
// containing block padded 5px a side, the box styled extra besides.
func stretchedWidth(t *testing.T, extra string) float32 {
	t.Helper()
	box := html.Div(css.Style("position: absolute; width: 0; min-width: stretch; height: 20px; " +
		"margin: 0 3px 0 2px; border: 3px solid; padding: 2px; box-sizing: content-box; " + extra))
	cb := html.Div(css.Style("position: relative; display: inline-block; width: 50px; height: 40px; padding: 0 5px; " +
		"box-sizing: content-box"))
	cb.Append(box)
	d := usual.Document()
	d.Body().Append(cb)
	d.Layout(geom.V2(800, 600))

	boxes, ok := d.BoxesOf(box)
	require.True(t, ok)
	return boxes.Border.W
}

func TestAnAbsoluteMinWidthStretchesBetweenItsInsets(t *testing.T) {
	assert.InDelta(t, 50, stretchedWidth(t, ""), 0.01, "from its static position: 60 - 5 - 5")
	assert.InDelta(t, 45, stretchedWidth(t, "left: 10px"), 0.01, "60 - 10 - 5")
	assert.InDelta(t, 10, stretchedWidth(t, "right: 55px"), 0.01, "its border and padding at least")
}
