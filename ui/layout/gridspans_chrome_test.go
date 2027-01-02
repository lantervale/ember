//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestTracksAreSizedForWhatSpansThemAsInChrome sizes the tracks of grids whose items span some of them, or
// whose size is known once the tracks are: what a run of random grids beside Chrome had wrong (ember#2172).
func TestTracksAreSizedForWhatSpansThemAsInChrome(t *testing.T) {
	const (
		small = "width: 20px; height: 80px"
		large = "width: 120px; height: 220px"
		empty = ""
	)
	type item struct{ style, holds string }
	grids := map[string]map[string][]item{
		"rows take the minimum of an item that spans them": {
			"grid-template-rows: min-content minmax(auto, 80px)": {
				{"min-height: 1px; margin: 7px; grid-row: span 2", small},
			},
			"grid-template-rows: minmax(auto, min-content) minmax(auto, 80px); gap: 5px": {
				{"min-height: 0; grid-row: span 2", small},
			},
			"grid-template-rows: minmax(auto, 80px) minmax(min-content, 60px) 1fr; gap: 5px": {
				{"min-height: 0; grid-row: span 2", large},
			},
			"grid-template-rows: fit-content(60px) minmax(auto, 80px)": {
				{"max-height: 30px; grid-row: span 2", small},
				{"min-height: 0; grid-row: span 2", small},
			},
		},
		"an item asks for its padding at least": {
			"grid-template-rows: 0.3fr": {
				{"overflow: hidden; padding: 6px", empty},
				{"max-height: 30px", large},
			},
			"grid-template-rows: 20%; grid-template-columns: minmax(auto, 80px); width: min-content": {
				{"overflow: hidden; padding: 6px", empty},
			},
			"grid-template-rows: 1fr 50px; grid-template-columns: auto 0.5fr; width: min-content": {
				{"padding: 6px; height: 90px; grid-row: span 2; grid-column: span 2", small},
			},
		},
		"a fit-content() row grows past its limit for a minimum": {
			"grid-template-rows: fit-content(60px) minmax(auto, 80px); gap: 5px": {
				{"justify-self: start; grid-row: span 2", large},
				{"min-height: 0; padding: 6px", small},
			},
			"grid-template-columns: fit-content(60px) min-content; width: max-content": {
				{"min-width: 0; grid-column: span 2", large},
				{"", empty},
			},
		},
		"an empty item holds its track at nothing": {
			"grid-template-columns: max-content auto; float: left": {
				{"", empty},
				{"margin: 7px", empty},
				{"grid-column: span 2", large},
			},
			"grid-template-rows: max-content minmax(auto, 80px); grid-template-columns: 120px 60px": {
				{"min-height: 40px; grid-row: span 2", empty},
				{"overflow: hidden", empty},
				{"margin: 7px", empty},
			},
		},
		"rows of a share of the height are sized again once it is known": {
			"grid-template-rows: minmax(auto, min-content) 20%": {
				{"min-height: 1px", small},
			},
			"grid-template-rows: auto 20%": {
				{"padding: 6px", small},
				{"height: 50%", small},
			},
			"grid-template-rows: 20% 20%; min-height: 150px": {
				{"margin: 7px", small},
				{"padding: 6px", small},
			},
			"grid-template-rows: minmax(0, 1fr) 20%; min-height: 150px": {
				{"min-height: 40px", large},
			},
			"grid-template-rows: auto fit-content(30%); max-height: 60px": {
				{"min-height: 0; margin: 7px; grid-row: span 2", small},
				{"grid-row: span 2", empty},
			},
		},
		"columns share out the width their grid is held to": {
			"grid-template-columns: minmax(min-content, 1fr); width: min-content; min-width: 150px": {
				{"", large},
			},
			"grid-template-columns: 2fr auto 2fr; width: max-content; min-width: 150px": {
				{"", small},
			},
			"grid-template-columns: 0.5fr; float: left; max-width: 90px": {
				{"", large},
				{"", small},
			},
			"grid-template-columns: max-content; width: max-content; max-width: 90px": {
				{"", large},
			},
			"grid-template-columns: auto; width: max-content; max-width: 90px": {
				{"", large},
				{"", small},
			},
			"grid-template-columns: minmax(auto, 80px); width: min-content; min-width: 150px": {
				{"min-width: 0", small},
			},
			"grid-template-columns: 20% 30px; grid-template-rows: auto; float: left; min-width: 150px": {
				{"", small},
				{"", small},
			},
		},
		"flexible columns are as wide together as what spans them": {
			"grid-template-columns: 0.5fr; width: max-content": {
				{"min-width: 0", large},
			},
			"grid-template-columns: 0.3fr 0.3fr; float: left": {
				{"min-width: 0", large},
				{"min-width: 0", small},
			},
			"grid-template-columns: 1fr minmax(0, 1fr); width: max-content": {
				{"grid-column: span 2", small},
			},
			"grid-template-columns: 1fr 1fr; width: max-content": {
				{"", small},
				{"grid-column: span 2", large},
			},
			"grid-template-columns: minmax(0, 1fr) 0.5fr 1fr; float: left": {
				{"overflow: hidden; grid-column: span 2", large},
			},
		},
		"a row of less than one fr takes its share once": {
			"grid-template-rows: 0.3fr; grid-template-columns: fit-content(60px) 1fr": {
				{"min-height: 1px", large},
				{"min-height: 0", large},
				{"grid-column: span 2", small},
			},
			"grid-template-rows: 0.5fr; grid-template-columns: minmax(0, 1fr) 0.3fr fit-content(30%); gap: 5px": {
				{"min-height: 0; padding: 6px", large},
				{"grid-column: span 2", empty},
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
					height: 500px;
					overflow: hidden;
				}

				.grid {
					display: grid;
				}
			`))
			for sheet, items := range sheets {
				grid := html.Div(ui.Class("grid"), css.Style(sheet))
				for _, it := range items {
					held := html.Div(css.Style(it.holds))
					grid.Append(html.Div(css.Style(it.style), held))
				}
				room := html.Div(ui.Class("room"), grid)
				d.Body().Append(room)
			}

			uichrome.Match(t, d, geom.V2(1200, 800))
		})
	}
}
