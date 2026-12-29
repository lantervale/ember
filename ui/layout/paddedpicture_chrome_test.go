//go:build chrome

package layout_test

import (
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAPaddedPictureKeepsItsProportionsAsInChrome holds pictures with padding by one side: their
// proportions are those of the picture, its padding left out. An aspect-ratio of their own and two
// limits at once are not here: some flex boxes and grids still differ there (ember#2027).
func TestAPaddedPictureKeepsItsProportionsAsInChrome(t *testing.T) {
	boxes := []string{
		"",
		"display: inline-block",
		"float: left",
		"display: inline-flex",
		"display: inline-flex; flex-direction: column",
		"display: inline-flex; flex-direction: column; align-items: flex-start",
		"display: inline-grid",
	}
	limits := []string{
		"min-height: 34px",
		"max-height: 14px",
		"min-width: 140px",
		"max-width: 30px",
		"height: 30px",
		"width: 50px",
	}
	fsys := fstest.MapFS{"square.png": {Data: squarePNG(16)}, "wide.png": {Data: rectPNG(100, 40)}}
	d := usual.Document(ui.Images(fsys), css.CSS(`
		body { margin: 0; }
		.room { display: flow-root; height: 150px; }
		img { padding: 2px 5px; }
	`))
	for _, box := range boxes {
		for _, sizing := range []string{"border-box", "content-box"} {
			for _, limit := range limits {
				for _, src := range []string{"square.png", "wide.png"} {
					style := css.Style("box-sizing: " + sizing + "; " + limit)
					picture := html.Img(ui.Attr("src", src), style)
					d.Body().Append(html.Div(ui.Class("room"), html.Div(css.Style(box), picture)))
				}
			}
		}
	}

	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
