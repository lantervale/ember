package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// Importing css plugs the language of the CSS text HTML holds into every
// Document: an img's sizes and a source's media are read.
func TestImportingCSSReadsAnImgsSizesAndASourcesMedia(t *testing.T) {
	t.Parallel()
	img := html.Img(ui.Attr("srcset", "p100.png 100w, p400.png 400w"), ui.Attr("sizes", "(max-width: 500px) 100px, 50vw"))
	sourced := html.Img(ui.Attr("src", "p100.png"))
	pic := html.Picture(html.Source(ui.Attr("srcset", "p400.png"), ui.Attr("media", "(max-width: 10px)")), sourced)
	d := usual.Document()
	d.Body().Append(img, pic)

	d.Layout(geom.V2(400, 300))

	src, _ := ui.PictureOf(img)
	assert.Equal(t, "p100.png", src, "the slot sizes gives")
	src, _ = ui.PictureOf(sourced)
	assert.Equal(t, "p100.png", src, "the source whose media does not hold is skipped")
}
