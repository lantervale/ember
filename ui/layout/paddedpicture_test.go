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

// TestAPaddedPictureKeepsItsProportions makes a square picture of 16 points, with 5 of padding at
// its sides and 2 above and below, 14 high: the picture in it is 10 by 10, as in Chrome.
func TestAPaddedPictureKeepsItsProportions(t *testing.T) {
	var square bytes.Buffer
	require.NoError(t, png.Encode(&square, image.NewGray(image.Rect(0, 0, 16, 16))))
	fsys := fstest.MapFS{"square.png": {Data: square.Bytes()}}

	for _, box := range []string{"display: block", "float: left", "display: inline-flex; flex-direction: column"} {
		d := usual.Document(ui.Images(fsys))
		style := css.Style("box-sizing: border-box; padding: 2px 5px; max-height: 14px")
		picture := html.Img(ui.Attr("src", "square.png"), style)
		d.Body().Append(html.Div(css.Style(box), picture))

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, 20, d.BorderBox(picture).W, 0.01, box)
		assert.InDelta(t, 14, d.BorderBox(picture).H, 0.01, box)
	}
}
