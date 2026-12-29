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

// TestAnSvgOfAShareOfItsBoxIsDrawn sets an svg that has proportions alone in boxes as wide as their
// content, in a room of 160 points: it asks for 300, and has its share of the room.
func TestAnSvgOfAShareOfItsBoxIsDrawn(t *testing.T) {
	for _, box := range []string{"display: inline-flex", "display: inline-block", "float: left", "display: table"} {
		for size, want := range map[string]float64{"width: 100%": 160, "width: 50%": 80} {
			d := usual.Document()
			icon := html.Svg("", ui.Attr("viewBox", "0 0 10 10"), css.Style(size))
			d.Body().Append(html.Div(css.Style("width: 160px"), html.Div(css.Style(box), icon)))

			d.Layout(geom.V2(400, 300))

			assert.InDelta(t, want, d.BorderBox(icon).W, 0.01, "%s | %s", box, size)
			assert.InDelta(t, want, d.BorderBox(icon).H, 0.01, "%s | %s", box, size)
		}
	}
}
