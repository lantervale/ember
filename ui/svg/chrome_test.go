//go:build chrome

package svg_test

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An img is sized as Chrome sizes it for each kind of file: one asking
// for a width and a height, one with a view box alone, one with neither,
// one with a size and no view box, and one whose size has another ratio
// than its view box, by itself and under each way a page sizes it.
func TestSVGImagesAreSizedAsChromeSizesThem(t *testing.T) {
	ways := [][]ui.Arg{
		nil,
		{ui.Attr("width", "100")},
		{ui.Attr("height", "30")},
		{ui.Attr("width", "100"), ui.Attr("height", "30")},
		{css.Style("width: 120px")},
		{css.Style("height: 40px")},
		{css.Style("width: 90px; height: 70px")},
		{css.Style("max-width: 50px")},
		{css.Style("min-height: 200px")},
		{css.Style("width: 50%")},
		{css.Style("display: block")},
		{css.Style("max-width: 100%")},
		{css.Style("margin: 0 10px; padding: 5px; border: 2px solid")},
		{ui.Attr("width", "100"), css.Style("width: 60px")},
	}
	for _, src := range []string{"sized.svg", "shaped.svg", "bare.svg", "plain.svg", "squashed.svg"} {
		t.Run(src, func(t *testing.T) {
			d := usual.Document(css.Stylesheet(samples(t, "body { margin: 0; width: 500px; }"), "page.css"))
			for _, way := range ways {
				d.Body().Append(html.Div(html.Img(append([]ui.Arg{ui.Attr("src", src)}, way...)...)))
			}
			onLine := html.Img(ui.Attr("src", src), css.Style("height: 20px"))
			d.Body().Append(html.P(ui.Text("beside text "), onLine, ui.Text(" on a line")))
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// Where its block shrinks to its content, a picture with a view box
// alone adds nothing to it and is as wide: nothing, in a float or an
// inline block.
func TestSVGImagesInShrunkBlocksAndFlexRowsAreSizedAsChromeSizesThem(t *testing.T) {
	for _, src := range []string{"sized.svg", "shaped.svg", "bare.svg"} {
		t.Run(src, func(t *testing.T) {
			d := usual.Document(css.Stylesheet(samples(t, "body { margin: 0; width: 500px; }"), "page.css"))
			img := func(args ...ui.Arg) *ui.Node { return html.Img(append([]ui.Arg{ui.Attr("src", src)}, args...)...) }
			d.Body().Append(
				html.Div(css.Style("display: flex"), img(css.Style("height: 30px")), img(css.Style("width: 50px"))),
				html.Div(css.Style("display: flow-root"), html.Div(css.Style("float: left"), img())),
				html.Div(css.Style("display: inline-block"), img()),
			)
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// An svg element is sized as Chrome sizes one in a page: by its width
// and height attributes, in any unit, by its view box, and by the rules
// that name it.
func TestSvgElementsAreSizedAsChromeSizesThem(t *testing.T) {
	const shape = `<rect width="48" height="24" fill="#2a7"/>`
	ways := [][]ui.Arg{
		nil,
		{ui.Attr("width", "100")},
		{ui.Attr("height", "30")},
		{ui.Attr("width", "100"), ui.Attr("height", "30")},
		{ui.Attr("width", "3em"), ui.Attr("height", "3em")},
		{ui.Attr("width", "50%")},
		{css.Style("width: 120px")},
		{css.Style("height: 40px")},
		{css.Style("width: 90px; height: 70px")},
		{css.Style("max-width: 50px")},
		{css.Style("display: block")},
		{css.Style("margin: 0 10px; padding: 5px; border: 2px solid")},
		{ui.Attr("width", "100"), css.Style("width: 60px")},
		{ui.Class("icon")},
	}
	for name, box := range map[string][]ui.Arg{"view box": {ui.Attr("viewBox", "0 0 48 24")}, "bare": nil} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(ui.BrowserSheets(), css.CSS(`body { margin: 0; width: 500px; }
				.row svg { height: 20px; } svg.icon { width: 24px; height: 24px; }`))
			for _, way := range ways {
				d.Body().Append(html.Div(html.Svg(shape, append(slices.Clone(box), way...)...)))
			}
			d.Body().Append(
				html.P(ui.Text("beside text "), html.Svg(shape, append(slices.Clone(box), css.Style("height: 20px"))...),
					ui.Text(" on a line")),
				html.Div(ui.Class("row"), css.Style("display: flex"), html.Svg(shape, box...),
					html.Svg(shape, append(slices.Clone(box), ui.Attr("width", "60"))...)),
				html.Div(
					ui.Class("row"),
					css.Style("display: flex; width: 700px"),
					html.Svg(shape, box...),
					html.Svg(shape, box...),
				),
				html.Div(css.Style("display: inline-block"), html.Svg(shape, append(slices.Clone(box), ui.Attr("width", "40"))...)),
			)
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
