//go:build chrome

package layout_test

import (
	"slices"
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

// narrowRows are the rows whose width hangs on how narrow their items let them be.
var narrowRows = []string{ //nolint:gochecknoglobals // a constant list
	"display: inline-flex",
	"display: inline-flex; flex-wrap: wrap",
	"display: inline-flex; padding: 0 3px; border: 1px solid",
	"display: flex; width: min-content",
	"display: flex; width: max-content",
	"display: flex; width: fit-content",
}

// TestAFlexRowIsAsNarrowAsItsPicturesMayBeAsInChrome shrinks rows round a picture that asks for a
// share of their width: it asks for none of it where the row is at its narrowest.
func TestAFlexRowIsAsNarrowAsItsPicturesMayBeAsInChrome(t *testing.T) {
	sizes := []string{
		"",
		"width: 100%",
		"max-width: 100%",
		"max-width: 100%; height: auto",
		"width: 100%; height: 100%",
		"width: 50%",
		"max-width: 50%",
		"width: calc(100% - 4px)",
		"width: calc(50% + 7px)",
		"height: 100%",
		"width: 60px; max-width: 100%",
		"width: 100%; min-width: 30px",
		"width: 100%; max-width: 70px",
		"min-width: 100%",
		"width: 100%; padding: 0 3px; border: 1px solid; margin: 0 2px",
		"width: 100%; box-sizing: border-box; padding: 0 3px",
		"width: 100%; flex-shrink: 0",
		"width: 100%; flex: 1",
		"max-width: 100%; flex: none",
	}
	// an svg with these gives way in Chrome where the row is too short for it, and not in ember (#2027)
	givesWay := []string{
		"width: calc(50% + 7px)",
		"width: 100%; padding: 0 3px; border: 1px solid; margin: 0 2px",
	}
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}}
	for _, room := range []string{"20px", "160px"} {
		d := usual.Document(ui.Images(fsys), css.CSS(`
			body { margin: 0; }
			.room { height: 60px; width: `+room+`; }
		`))
		for _, row := range narrowRows {
			for _, size := range sizes {
				pictures := []*ui.Node{html.Img(ui.Attr("src", "wide.png"))}
				if !slices.Contains(givesWay, size) {
					pictures = append(pictures,
						html.Svg(`<svg><path d="M0 0H9V9H0z"/></svg>`),
						html.Svg(`<svg viewBox="0 0 10 10"><path d="M0 0H9V9H0z"/></svg>`))
				}
				for _, picture := range pictures {
					css.SetStyle(picture, size)
					d.Body().Append(html.Div(ui.Class("room"), html.Span(css.Style(row), picture)))
				}
			}
		}

		r := uichrome.Match(t, d, geom.V2(800, 600))
		t.Logf("in %s: %d boxes, max delta %.3f pt", room, r.Boxes, r.MaxDelta)
	}
}

// TestAFlexRowIsAsNarrowAsItsItemsAskAsInChrome shrinks rows round items that hold a box of 40
// points: a row is as wide as its items ask, though they may shrink further once it is.
func TestAFlexRowIsAsNarrowAsItsItemsAskAsInChrome(t *testing.T) {
	items := []string{
		"",
		"width: 60px",
		"width: 60px; min-width: 0",
		"width: 60px; overflow: hidden",
		"width: 30px",
		"min-width: 0",
		"overflow: hidden",
		"max-width: 30px",
		"width: 100%",
		"width: 50%",
		"flex: 1",
		"flex: none; width: 60px",
		"flex: none; width: 60px; max-width: 30px",
	}
	bases := []string{
		"flex: 0 0 60px",
		"flex: 1 0 60px",
		"flex: 1 1 60px",
		"flex: 0 0 10px",
		"flex: 1 0 10px",
		"flex: 0 1 10px",
		"flex: 1 0 60px; max-width: 50px; margin: 0 3px",
	}
	d := usual.Document(css.CSS(`
		body { margin: 0; }
		.room { width: 20px; height: 30px; }
		.held { width: 40px; height: 9px; }
	`))
	for _, row := range narrowRows {
		asked := items
		if !strings.Contains(row, "wrap") { // a wrapping row has a basis otherwise (#2027)
			asked = slices.Concat(items, bases)
		}
		for _, item := range asked {
			first := html.Div(css.Style(item), html.Div(ui.Class("held")))
			second := html.Div(css.Style("width: 15px"))
			d.Body().Append(html.Div(ui.Class("room"), html.Span(css.Style(row), first, second)))
		}

		words := html.Div(ui.Text("some words here"))
		more := html.Div(ui.Text("and more"))
		d.Body().Append(html.Div(css.Style("width: 60px"), html.Span(css.Style(row), words, more)))
	}

	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
