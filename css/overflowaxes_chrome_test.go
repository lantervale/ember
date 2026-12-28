//go:build chrome

package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// Each pair of overflows computes as in Chrome: visible beside an axis that scrolls or
// hides is auto, and clip stays.
func TestOverflowAxesComputeAsInChrome(t *testing.T) {
	overflows := []string{"visible", "hidden", "clip", "auto", "scroll"}
	d := usual.Document()
	var boxes []*ui.Node
	for _, x := range overflows {
		for _, y := range overflows {
			box := html.Div()
			box.SetAttr("style", "overflow-x: "+x+"; overflow-y: "+y)
			boxes = append(boxes, box)
			d.Body().Append(box)
		}
	}
	d.Layout(geom.V2(800, 600))
	names := []string{"overflow-x", "overflow-y"}

	want, err := uichrome.StylesAfterScaled(d, geom.V2(800, 600), 1, names, "")
	require.NoError(t, err)

	computed := want[len(want)-len(boxes):]
	for i, box := range boxes {
		written, _ := box.Attr("style")
		for _, name := range names {
			alone, _ := css.ComputedValue(d, box, name)
			assert.Equal(t, computed[i][name], alone, "%s of %s", name, written)
		}
	}
}
