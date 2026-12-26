package ui_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A box of a definite height measuring its width measures its content
// against that height: a square picture of height 100% in a 100px tall
// fieldset sized min-content is 100px wide, and so is the fieldset, its
// percentage padding left out of the picture's basis, as Chrome lays out
// WPT's fieldset-intrinsic-size-percent.
func TestABoxMeasuresItsWidthAtItsOwnHeight(t *testing.T) {
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewRGBA(image.Rect(0, 0, 200, 200))))
	src := "data:image/png;base64," + base64.StdEncoding.EncodeToString(file.Bytes())

	for _, own := range []string{
		"width: min-content; height: 100px; padding: 10% 0",
		"width: max-content; height: 100px",
		"width: fit-content; height: 100px",
	} {
		picture := html.Img(ui.Attr("src", src), css.Style("display: block; height: 100%"))
		fieldset := html.Fieldset(css.Style("margin: 0; border: 0; padding: 0; "+own), picture)
		d := usual.Document(ui.BrowserSheets())
		d.Body().Append(html.Div(css.Style("width: 300px"), fieldset))
		d.Layout(geom.V2(800, 600))

		pictureBoxes, ok := d.BoxesOf(picture)
		require.True(t, ok)
		fieldsetBoxes, _ := d.BoxesOf(fieldset)

		assert.InDelta(t, 100, pictureBoxes.Border.W, 0.01, "the picture: %s", own)
		assert.InDelta(t, 100, fieldsetBoxes.Border.W, 0.01, "the fieldset: %s", own)
	}
}
