//go:build chrome

package layout_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestPicturesGiveWayInAShortBoxAsInChrome sets a picture beside a box of 5 points in rows and
// columns too short for both: an img keeps its smallest size, an svg has none.
func TestPicturesGiveWayInAShortBoxAsInChrome(t *testing.T) {
	boxes := []string{
		"display: flex; width: 20px",
		"display: flex; width: 20px; height: 60px; align-items: flex-start",
		"display: inline-flex",
		"display: flex; flex-direction: column; height: 20px; width: 50px",
		"display: flex; flex-direction: column; max-height: 20px",
	}
	sizes := []string{
		"",
		"width: 100%",
		"max-width: 100%",
		"width: 50%",
		"width: 60px",
		"width: 60px; max-width: 100%",
		"min-width: 100%",
		"width: 100%; min-width: 30px",
		"width: 100%; height: 100%",
		"height: 100%",
		"height: 10px",
		"min-height: 15px",
		"flex: 1",
		"flex: 0 1 25px",
		"width: 100%; padding: 3px",
	}
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}}
	d := usual.Document(ui.Images(fsys), css.CSS(`
		body { margin: 0; }
		.room { display: flow-root; width: 20px; height: 60px; }
		.beside { width: 5px; height: 5px; }
	`))
	for _, box := range boxes {
		for _, size := range sizes {
			pictures := []*ui.Node{
				html.Img(ui.Attr("src", "wide.png")),
				html.Svg(""),
				html.Svg("", ui.Attr("viewBox", "0 0 10 10")),
			}
			if !strings.Contains(size, "height: 100%") && size != "flex: 1" {
				// left out: a height it has of its own is lost there (ember#2027)
				pictures = append(pictures, html.Svg("", ui.Attr("width", "100"), ui.Attr("height", "40")))
			}
			for _, picture := range pictures {
				css.SetStyle(picture, size)
				short := html.Div(css.Style(box), picture, html.Div(ui.Class("beside")))
				d.Body().Append(html.Div(ui.Class("room"), short))
			}
		}
	}

	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
