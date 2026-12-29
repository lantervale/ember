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

// TestAPictureKeepsItsShapeInAFlexBoxAsInChrome sets a picture that its limits narrow or widen in
// rows and columns, under each align-items: the side it is not given follows from the other.
func TestAPictureKeepsItsShapeInAFlexBoxAsInChrome(t *testing.T) {
	boxes := []string{
		"flex-direction: column",
		"flex-direction: column; width: 20px",
		"flex-direction: column; height: 20px",
		"flex-direction: column; height: 80px",
		"flex-direction: column; min-height: 90px; justify-content: center",
		"flex-direction: column; flex-wrap: wrap",
		"flex-direction: row",
		"flex-direction: row; width: 20px",
		"flex-direction: row; height: 20px",
		"flex-direction: row; height: 80px",
		"flex-direction: row; flex-wrap: wrap",
	}
	aligned := []string{"normal", "stretch", "flex-start", "center", "flex-end", "baseline"}
	sizes := []string{
		"",
		"max-width: 100%",
		"max-width: 100%; height: auto",
		"max-width: 50%",
		"max-width: 30px",
		"min-width: 120px",
		"max-height: 10px",
		"min-height: 50px",
		"max-width: 100%; max-height: 10px",
		"max-width: 100%; min-height: 30px",
		"max-width: 100%; flex: 1",
		"max-width: 100%; flex-shrink: 0",
		"max-width: 100%; padding: 3px; border: 1px solid",
		"max-width: 100%; padding: 3px; box-sizing: border-box",
		"max-width: 100%; margin: 0 5px",
		"width: 100%",
		"width: 50px",
		"width: 80px; max-width: 100%",
		"height: 20px",
		"height: 60px; max-width: 100%",
	}
	pictures := []func(size string) *ui.Node{
		func(size string) *ui.Node { return html.Img(ui.Attr("src", "wide.png"), css.Style(size)) },
		func(size string) *ui.Node { return html.Img(ui.Attr("src", "tall.png"), css.Style(size)) },
		func(size string) *ui.Node {
			return html.Img(ui.Attr("src", "wide.png"), ui.Attr("width", "80"), css.Style(size))
		},
		func(size string) *ui.Node {
			return html.Img(ui.Attr("src", "wide.png"), ui.Attr("height", "30"), css.Style(size))
		},
	}
	const heightAlone = 3 // the last picture, which has its height given and no width
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}, "tall.png": {Data: rectPNG(40, 100)}}

	for _, box := range boxes {
		t.Run(box, func(t *testing.T) {
			d := usual.Document(ui.Images(fsys), css.CSS(`
				body { margin: 0; }
				.room { display: flow-root; width: 60px; height: 160px; }
				.box { display: flex; `+box+`; }
			`))
			wrappingColumn := strings.Contains(box, "column; flex-wrap")
			for _, align := range aligned {
				if wrappingColumn && (align == "normal" || align == "stretch") {
					continue // its line is not as wide as Chrome's (ember#2027)
				}
				for _, size := range sizes {
					for i, picture := range pictures {
						if i == heightAlone && strings.Contains(size, "flex: 1") {
							continue // its height is held as its smallest (ember#2027)
						}
						held := html.Div(ui.Class("box"), css.Style("align-items: "+align), picture(size))
						d.Body().Append(html.Div(ui.Class("room"), held))
					}
				}
			}

			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
