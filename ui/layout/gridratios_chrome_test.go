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

// TestItemsWithARatioAreSizedAsInChrome lays out grids whose items have an aspect-ratio: what a run of random
// grids beside Chrome had wrong (ember#2172).
func TestItemsWithARatioAreSizedAsInChrome(t *testing.T) {
	const (
		small = "width: 20px; height: 80px"
		large = "width: 120px; height: 220px"
		empty = ""
		words = "six words of 30 by 20"
	)
	type item struct{ style, holds string }
	grids := map[string]map[string][]item{
		"the content may pass the ratio's height": {
			"grid-template-columns: 50px 50px": {
				{"aspect-ratio: 2", small},
				{"aspect-ratio: 1", empty},
			},
			"grid-template-columns: 100px": {
				{"aspect-ratio: 1 / 2", small},
				{"aspect-ratio: 2; padding: 6px", small},
			},
			"grid-template-columns: 60px 1fr": {
				{"width: 70px; aspect-ratio: 1", large},
				{"width: 70px; aspect-ratio: 2; box-sizing: border-box; padding: 6px", small},
			},
		},
		"a min-height or a scroller holds it to the ratio": {
			"grid-template-columns: 100px": {
				{"aspect-ratio: 2; min-height: 0", small},
				{"aspect-ratio: 2; min-height: 1px", large},
				{"aspect-ratio: 4; min-height: 40px", small},
				{"aspect-ratio: 2; overflow: hidden", small},
			},
			"grid-template-columns: 100px 100px": {
				{"justify-self: start; aspect-ratio: 2; min-height: 0", small},
				{"align-self: start; justify-self: center; aspect-ratio: 2; min-height: 1px", small},
			},
			"grid-template-columns: 40px": {
				{"aspect-ratio: 2; min-height: 0", words},
				{"aspect-ratio: 2; min-height: 1px", words},
			},
		},
		"a height of its own is no narrower than its content": {
			"grid-template-columns: 200px": {
				{"height: 20px; aspect-ratio: 1", small},
				{"height: 20px; aspect-ratio: 1; min-width: 0", large},
				{"height: 30px; aspect-ratio: 1", large},
			},
			"grid-template-columns: auto; float: left": {
				{"height: 30px; aspect-ratio: 1", large},
			},
		},
		"a limit that comes by the ratio holds an auto size alone": {
			"grid-template-columns: 200px": {
				{"width: 70px; min-height: 40px; aspect-ratio: 2", small},
				{"height: 90px; max-width: 60px; aspect-ratio: 1", empty},
			},
		},
		"a height in percent of a row not sized yet is the ratio's": {
			"grid-template-columns: 50px; min-height: 150px": {
				{"align-self: start; height: 50%; aspect-ratio: 2", small},
			},
			"grid-template-columns: 50px; min-height: 100px": {
				{"align-self: start; height: 50%; aspect-ratio: 2", words},
			},
			"grid-template-columns: 60px 60px": {
				{"justify-self: start; height: 50%; aspect-ratio: 2", small},
				{"height: 50%; aspect-ratio: 1; padding: 6px", small},
			},
		},
		"the ratio is that of the box its box-sizing names": {
			"grid-template-columns: 100px": {
				{"box-sizing: content-box; padding: 6px; aspect-ratio: 2", empty},
				{"box-sizing: border-box; padding: 6px; aspect-ratio: 2", empty},
				{"box-sizing: content-box; padding: 6px 20px; aspect-ratio: 1", empty},
				{"box-sizing: content-box; padding: 6px 20px; aspect-ratio: 1; width: 40px", empty},
				{"box-sizing: content-box; padding: 6px 20px; aspect-ratio: 2; max-width: 60px", small},
			},
		},
	}
	for name, sheets := range grids {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body {
					margin: 0;
				}

				.room {
					position: relative;
					width: 400px;
					height: 900px;
					overflow: hidden;
				}

				.grid {
					display: grid;
				}
			`))
			for sheet, items := range sheets {
				grid := html.Div(ui.Class("grid"), css.Style(sheet))
				for _, it := range items {
					box := html.Div(css.Style(it.style))
					if it.holds == words {
						for range 6 {
							box.Append(html.I(css.Style("display: inline-block; width: 30px; height: 20px")))
						}
					} else {
						box.Append(html.Div(css.Style(it.holds)))
					}
					grid.Append(box)
				}
				room := html.Div(ui.Class("room"), grid)
				d.Body().Append(room)
			}

			uichrome.Match(t, d, geom.V2(1200, 800))
		})
	}
}

// TestABlockMayPassItsRatioAsInChrome lays out blocks and floats whose content is higher than their
// aspect-ratio has them.
func TestABlockMayPassItsRatioAsInChrome(t *testing.T) {
	d := usual.Document()
	for _, style := range []string{
		"width: 50px; aspect-ratio: 1",
		"width: 50px; aspect-ratio: 1; min-height: 0",
		"max-width: 50px; aspect-ratio: 1",
		"max-width: 50px; aspect-ratio: 1; padding: 6px",
		"float: left; max-width: 50px; aspect-ratio: 1",
		"float: left; aspect-ratio: 2",
	} {
		held := html.Div(css.Style("width: 20px; height: 80px"))
		box := html.Div(css.Style(style), held)
		d.Body().Append(html.Div(css.Style("display: flow-root; width: 200px"), box))
	}

	uichrome.Match(t, d, geom.V2(1200, 800))
}

// TestAMaxWidthHoldsTheRatiosHeightAsInChrome lays out the boxes whose max-width limits their height too, by
// the ratio: pictures in a grid, and the items of a flex column.
func TestAMaxWidthHoldsTheRatiosHeightAsInChrome(t *testing.T) {
	fsys := fstest.MapFS{"wide.png": {Data: rectPNG(100, 40)}}
	d := usual.Document(ui.Images(fsys))
	for _, style := range []string{
		"width: 100%; max-width: 90px; aspect-ratio: 1",
		"max-width: 90px; aspect-ratio: 1",
		"width: 100%; max-width: 90px; aspect-ratio: auto 1",
		"width: 100%; max-width: 90px; max-height: 50px; aspect-ratio: 1",
	} {
		picture := html.Img(ui.Attr("src", "wide.png"), css.Style(style))
		d.Body().Append(html.Div(css.Style("display: grid; width: 400px"), picture))
	}
	for _, style := range []string{
		"max-width: 90px; aspect-ratio: 2",
		"max-width: 90px; aspect-ratio: 1",
		"max-width: 90px; aspect-ratio: 2; padding: 6px",
		"max-width: 90px; aspect-ratio: 2; align-self: flex-start",
	} {
		held := html.Div(css.Style("width: 20px; height: 80px"))
		item := html.Div(css.Style(style), held)
		d.Body().Append(html.Div(css.Style("display: flex; flex-direction: column; width: 400px"), item))
	}

	uichrome.Match(t, d, geom.V2(1200, 1200))
}
