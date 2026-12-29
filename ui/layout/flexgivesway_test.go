package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnSvgGivesWayInAShortColumn sets an svg of 40 points above a box of 40 that keeps its height,
// in a column of 60: 20 are left to it, as in Chrome.
func TestAnSvgGivesWayInAShortColumn(t *testing.T) {
	d := usual.Document()
	icon := html.Svg("", ui.Attr("width", "100"), ui.Attr("height", "40"))
	kept := html.Div(css.Style("height: 40px; flex-shrink: 0"))
	column := html.Div(css.Style("display: flex; flex-direction: column; width: 50px; height: 60px"), icon, kept)
	d.Body().Append(column)

	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, 20, d.BorderBox(icon).H, 0.01)
	assert.InDelta(t, 40, d.BorderBox(kept).H, 0.01)
}
