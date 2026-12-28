package ui_test

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func pngOf(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

func TestImagesGivesUrlsAndImgSourcesAFileSystemOfTheirOwn(t *testing.T) {
	art := fstest.MapFS{"icons/bow.png": {Data: pngOf(16, 12)}, "wall.png": {Data: pngOf(8, 8)}}
	tile := html.Div(ui.ID("tile"))
	icon := html.Img(ui.Attr("src", "icons/bow.png"))
	d := usual.Document(css.CSS(`#tile { width: 16px; height: 16px; background-image: url(wall.png); }`), ui.Images(art))
	d.Body().Append(tile, icon)
	d.Layout(geom.V2(200, 100))
	assert.Empty(t, d.Warnings(), "both found in the images' file system")
	assert.Equal(t, float32(16), d.BorderBox(icon).W, "the img takes its picture's size")
	assert.Equal(t, float32(12), d.BorderBox(icon).H)
}

func TestAnImageMissingFromEveryFileSystemIsAWarning(t *testing.T) {
	d := usual.Document(ui.Images(fstest.MapFS{}))
	d.Body().Append(html.Img(ui.Attr("src", "nowhere.png")))
	d.Layout(geom.V2(200, 100))
	assert.NotEmpty(t, d.Warnings())
}
