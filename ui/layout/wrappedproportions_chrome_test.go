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

// TestAStretchedItemKeepsItsProportionsWhereLinesWrapAsInChrome holds flex boxes that wrap, one to three
// items in each: an item with proportions has its height from its own width there, not from that of the line
// it is stretched to. A column of a set height that is as wide as its items is not here: it is still of
// another width than Chrome's (ember#2027).
func TestAStretchedItemKeepsItsProportionsWhereLinesWrapAsInChrome(t *testing.T) {
	boxes := []string{
		"flex-flow: column wrap",
		"flex-flow: column wrap; height: 90px",
		"flex-flow: column wrap; height: 90px; align-content: flex-start",
		"flex-flow: column wrap-reverse; height: 90px",
		"flex-flow: column wrap; max-height: 90px",
		"flex-flow: column wrap; display: inline-flex",
		"flex-flow: row wrap",
		"flex-flow: row wrap; height: 90px",
		"flex-flow: row wrap; height: 90px; align-content: flex-start",
	}
	sizes := []string{
		"",
		"max-width: 50%",
		"width: 100%",
		"flex: 1",
		"flex: 1; max-width: 100%",
		"min-width: 70px",
		"margin: 0 5px",
		"padding: 3px",
		"min-height: 0",
		"max-height: 30px",
	}
	picture := func(src, style string) *ui.Node { return html.Img(ui.Attr("src", src), css.Style(style)) }
	items := map[string]func(size string) *ui.Node{
		"a wide picture": func(size string) *ui.Node { return picture("wide.png", size) },
		"a tall picture": func(size string) *ui.Node { return picture("tall.png", size) },
		"a picture with an aspect-ratio": func(size string) *ui.Node {
			return picture("wide.png", "aspect-ratio: 1; "+size)
		},
		"an svg": func(size string) *ui.Node {
			return html.Svg("", ui.Attr("width", "100"), ui.Attr("height", "40"), css.Style(size))
		},
		"a block with an aspect-ratio": func(size string) *ui.Node {
			return html.Div(css.Style("aspect-ratio: 2; "+size), html.Div(ui.Class("held")))
		},
		"a block": func(size string) *ui.Node {
			return html.Div(css.Style(size), html.Div(ui.Class("held")))
		},
	}
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}, "tall.png": {Data: rectPNG(40, 100)}}

	for name, item := range items {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(ui.Images(fsys), css.CSS(`
				body { margin: 0; }
				.room { display: flow-root; width: 160px; height: 400px; }
				.box { display: flex; }
				.held { width: 50px; height: 10px; }
			`))
			for _, box := range boxes {
				for _, size := range sizes {
					for count := 1; count <= 3; count++ {
						held := html.Div(ui.Class("box"), css.Style(box))
						for range count {
							held.Append(item(size))
						}
						d.Body().Append(html.Div(ui.Class("room"), held))
					}
				}
			}

			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
