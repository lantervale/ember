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

// columnsTop is where the first line of a 90px tall multi-column
// container of two lines, aligned by alignContent, starts below its top.
func columnsTop(t *testing.T, alignContent string) float32 {
	t.Helper()
	first := html.Div(css.Style("height: 10px"))
	container := html.Div(css.Style("width: 400px; height: 90px; columns: 2; align-content: "+alignContent),
		first, html.Div(css.Style("height: 10px")))
	d := usual.Document()
	d.Body().Append(container)
	d.Layout(geom.V2(800, 600))

	line, ok := d.BoxesOf(first)
	require.True(t, ok)
	box, _ := d.BoxesOf(container)
	return line.Border.Y - box.Border.Y
}

func TestAlignContentPlacesTheColumnsOfAMulticolContainer(t *testing.T) {
	assert.InDelta(t, 0, columnsTop(t, "start"), 0.01)
	assert.InDelta(t, 40, columnsTop(t, "center"), 0.01, "two lines balanced, 10px high, in 90px")
	assert.InDelta(t, 80, columnsTop(t, "end"), 0.01)
}
