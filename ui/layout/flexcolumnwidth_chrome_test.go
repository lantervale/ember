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

// TestAFlexColumnIsAsWideAsItsPicturesAskAsInChrome sets a picture in columns that have no width of
// their own, alone and above a text, in a room too narrow for it and in one that is not. An svg
// with a size in its attributes is left out: a rule makes it lose that size (ember#2002).
func TestAFlexColumnIsAsWideAsItsPicturesAskAsInChrome(t *testing.T) {
	columns := []string{
		"display: inline-flex",
		"display: inline-flex; align-items: flex-start",
		"display: inline-flex; align-items: center; padding: 0 3px; border: 1px solid",
		"display: flex; float: left",
		"display: flex; width: min-content",
		"display: flex; width: max-content",
		"display: flex; width: fit-content",
		"display: inline-flex; max-width: 50px",
		"display: inline-flex; min-width: 30px",
	}
	sizes := []string{
		"",
		"width: 100%",
		"max-width: 100%",
		"max-width: 100%; height: auto",
		"width: 50%",
		"max-width: 50%",
		"width: 60px",
		"width: 60px; max-width: 100%",
		"width: 100%; min-width: 30px",
		"width: 100%; max-width: 70px",
		"width: 100%; padding: 0 3px; margin: 0 2px",
		"height: 100%",
		"height: 20px",
		"align-self: center",
		"flex: 1",
	}
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}}
	for _, room := range []string{"20px", "160px"} {
		d := usual.Document(ui.Images(fsys), css.CSS(`
			body { margin: 0; }
			.room { display: flow-root; width: `+room+`; height: 400px; }
			.column { flex-direction: column; }
		`))
		for _, column := range columns {
			for _, size := range sizes {
				pictures := []func() *ui.Node{
					func() *ui.Node { return html.Img(ui.Attr("src", "wide.png")) },
					func() *ui.Node { return html.Svg("") },
					func() *ui.Node { return html.Svg("", ui.Attr("viewBox", "0 0 10 10")) },
				}
				for _, picture := range pictures {
					alone, above := picture(), picture()
					css.SetStyle(alone, size)
					css.SetStyle(above, size)
					words := html.Div(ui.Text("some words"))

					d.Body().Append(
						html.Div(ui.Class("room"), html.Div(ui.Class("column"), css.Style(column), alone)),
						html.Div(ui.Class("room"), html.Div(ui.Class("column"), css.Style(column), above, words)),
					)
				}
			}
		}

		r := uichrome.Match(t, d, geom.V2(800, 600))
		t.Logf("in %s: %d boxes, max delta %.3f pt", room, r.Boxes, r.MaxDelta)
	}
}
