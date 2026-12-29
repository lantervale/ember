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

// TestAGridIsAsLargeAsItsPicturesAskAsInChrome sets a picture in grids that take a side, or both,
// from what they hold, alone and above a text. A picture as high as a share of its row is left out
// of a grid of 20 points and of one of two columns: its width there is still another (ember#2027).
func TestAGridIsAsLargeAsItsPicturesAskAsInChrome(t *testing.T) {
	grids := []string{
		"display: inline-grid",
		"display: inline-grid; height: 20px",
		"display: inline-grid; align-items: start; justify-items: start",
		"display: inline-grid; place-items: center",
		"display: grid; float: left",
		"display: grid; width: min-content",
		"display: grid; width: max-content",
		"display: grid; grid-template-columns: auto auto",
		"display: inline-grid; grid-template-columns: 1fr",
		"display: grid",
	}
	sizes := []string{
		"",
		"width: 100%",
		"max-width: 100%",
		"max-width: 100%; height: auto",
		"width: 50%",
		"width: 60px",
		"height: 100%",
		"max-height: 100%",
		"width: 100%; height: 100%",
		"height: 20px",
		"width: 100%; min-width: 30px",
	}
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}}
	for _, room := range []string{"20px", "160px"} {
		t.Run("in "+room, func(t *testing.T) {
			d := usual.Document(ui.Images(fsys), css.CSS(`
				body { margin: 0; }
				.room { display: flow-root; width: `+room+`; height: 400px; }
			`))
			for _, grid := range grids {
				for _, size := range sizes {
					ofItsRow := size == "height: 100%" || size == "width: 100%; height: 100%"
					if ofItsRow && (strings.Contains(grid, "20px") || strings.Contains(grid, "auto auto")) {
						continue
					}
					pictures := []func() *ui.Node{
						func() *ui.Node { return html.Img(ui.Attr("src", "wide.png"), css.Style(size)) },
						func() *ui.Node { return html.Svg("", css.Style(size)) },
						func() *ui.Node { return html.Svg("", ui.Attr("viewBox", "0 0 10 10"), css.Style(size)) },
						func() *ui.Node {
							return html.Svg("", ui.Attr("width", "100"), ui.Attr("height", "40"), css.Style(size))
						},
					}
					for _, picture := range pictures {
						words := html.Div(ui.Text("some words"))
						d.Body().Append(
							html.Div(ui.Class("room"), html.Div(css.Style(grid), picture())),
							html.Div(ui.Class("room"), html.Div(css.Style(grid), picture(), words)),
						)
					}
				}
			}

			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
