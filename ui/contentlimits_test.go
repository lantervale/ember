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

// pictureOf is a data URL of a green PNG of w by h pixels.
func pictureOf(t *testing.T, w, h int) string {
	t.Helper()
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewRGBA(image.Rect(0, 0, w, h))))
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(file.Bytes())
}

// A box's min-content width, read for its min-width or max-width, is measured at the box's
// own height: a fieldset of height 100px (its min-width min-content from the browser's
// sheet) holding a square picture of height 100% is 100px wide, as Chrome lays out WPT's
// intrinsic-percent-replaced-022 and -023.
func TestAContentKeywordLimitIsMeasuredAtTheBoxsOwnHeight(t *testing.T) {
	cases := []struct {
		own  string
		want float32
	}{
		{own: "height: 100px; padding: 0", want: 100},
		{own: "height: 80px; padding: 10px", want: 100},
	}
	for _, c := range cases {
		t.Run(c.own, func(t *testing.T) {
			picture := html.Img(ui.Attr("src", pictureOf(t, 200, 200)), css.Style("height: 100%"))
			fieldset := html.Fieldset(css.Style("margin: 0; border: 0; width: fit-content; "+c.own), picture)
			d := usual.Document(ui.BrowserSheets())
			d.Body().Append(fieldset)
			d.Layout(geom.V2(800, 600))

			box, ok := d.BoxesOf(fieldset)
			require.True(t, ok)
			assert.InDelta(t, c.want, box.Border.W, 0.01)
		})
	}
}

// A box of an aspect ratio and a definite height has that height transferred as its
// max-content width, so max-width: max-content keeps it: a 500px tall square item with
// box-sizing: border-box is 500px wide, as Chrome lays out WPT's
// border-box-and-max-content-002.
func TestAContentKeywordLimitTakesTheTransferredSize(t *testing.T) {
	item := html.Div(
		css.Style("max-width: max-content; height: 500px; aspect-ratio: 1; padding: 10px 20px; box-sizing: border-box"),
	)
	wrapper := html.Div(css.Style("width: max-content"), item)
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(wrapper)
	d.Layout(geom.V2(800, 600))

	itemBox, ok := d.BoxesOf(item)
	require.True(t, ok)
	wrapperBox, _ := d.BoxesOf(wrapper)
	assert.InDelta(t, 500, itemBox.Border.W, 0.01)
	assert.InDelta(t, 500, wrapperBox.Border.W, 0.01)
}
