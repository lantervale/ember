package layout_test

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAPictureNarrowedInAFlexBoxKeepsItsShape sets a picture of 100 by 40 in boxes of 60 points
// that do not stretch it: narrowed to 60, it is 24 high, as in Chrome.
func TestAPictureNarrowedInAFlexBoxKeepsItsShape(t *testing.T) {
	var wide bytes.Buffer
	require.NoError(t, png.Encode(&wide, image.NewGray(image.Rect(0, 0, 100, 40))))
	fsys := fstest.MapFS{"wide.png": {Data: wide.Bytes()}}

	for _, direction := range []string{"row", "column"} {
		for _, align := range []string{"flex-start", "center", "flex-end"} {
			d := usual.Document(ui.Images(fsys))
			picture := html.Img(ui.Attr("src", "wide.png"), css.Style("max-width: 100%"))
			box := "display: flex; width: 60px; flex-direction: " + direction + "; align-items: " + align
			d.Body().Append(html.Div(css.Style(box), picture))

			d.Layout(geom.V2(400, 300))

			assert.InDelta(t, 60, d.BorderBox(picture).W, 0.01, box)
			assert.InDelta(t, 24, d.BorderBox(picture).H, 0.01, box)
		}
	}
}
