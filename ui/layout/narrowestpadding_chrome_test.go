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

// TestABlockAtItsNarrowestKeepsThePaddingOfItsPictureAsInChrome holds blocks of width: min-content
// around a picture or a form control whose width is a share of theirs. A picture asks for its
// min-width, its padding and its border alone; a control keeps the points that its width adds to the
// share, and gives way to a width, not to a max-width.
func TestABlockAtItsNarrowestKeepsThePaddingOfItsPictureAsInChrome(t *testing.T) {
	held := map[string]func(...ui.Arg) *ui.Node{
		"img": func(args ...ui.Arg) *ui.Node {
			return html.Img(append(args, ui.Attr("src", "wide.png"))...)
		},
		"svg": func(args ...ui.Arg) *ui.Node {
			return html.Svg("", append(args, ui.Attr("width", "100"), ui.Attr("height", "40"))...)
		},
		"input":    html.Input,
		"textarea": html.Textarea,
		"select": func(args ...ui.Arg) *ui.Node {
			return html.Select(append(args, html.Option(ui.Text("a choice of some length")))...)
		},
		"range": func(args ...ui.Arg) *ui.Node {
			return html.Input(append(args, ui.Attr("type", "range"))...)
		},
	}
	widths := []string{
		"width: 100%",
		"width: 50%",
		"max-width: 100%",
		"width: calc(50% + 10px)",
		"width: calc(50% + 40px); max-width: 30px",
		"width: 100%; max-width: 50%",
		"width: 60px; max-width: 100%",
	}
	edges := []string{
		"padding: 0; border: 0",
		"padding: 3px; border: 0",
		"padding: 3px; border: 2px solid; margin: 0 4px",
		"padding: 3px; border: 0; min-width: 20px",
		"padding: 3px; border: 0; min-width: 4px",
		"padding: 3px; border: 0; min-width: 50%",
	}
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}}

	for name, element := range held {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(ui.Images(fsys), css.CSS(`
				body { margin: 0; }
				.narrowest { width: min-content; }
				select { height: 20px; vertical-align: top; }
			`))
			for _, width := range widths {
				if width == "max-width: 100%" && (name == "input" || name == "textarea") {
					continue // as wide as the system's font makes it
				}
				for _, edge := range edges {
					for _, sizing := range []string{"border-box", "content-box"} {
						style := css.Style("box-sizing: " + sizing + "; " + width + "; " + edge)
						d.Body().Append(html.Div(ui.Class("narrowest"), element(style)))
					}
				}
			}

			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
