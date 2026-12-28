//go:build chrome

package layout_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAGridIsAsSmallAsItsItemsMayBeAsInChrome measures grids of one item, of a content of
// 2,000 points, in each way a grid is measured for its content: an item that may shrink asks
// its track for its own smallest size, and not for its content's.
func TestAGridIsAsSmallAsItsItemsMayBeAsInChrome(t *testing.T) {
	tracks := []string{
		"1fr", "4fr 1fr", "0.5fr", "auto", "auto auto", "minmax(0, 1fr)", "minmax(min-content, 1fr)",
		"minmax(auto, 300px)", "fit-content(300px)", "min-content", "max-content", "minmax(auto, min-content)",
		"1fr auto", "50px 1fr",
	}
	items := []string{
		"", "min-SIZE: 1px", "min-SIZE: 0", "overflow: hidden", "min-SIZE: 150px", "SIZE: 400px",
		"SIZE: 400px; min-SIZE: 1px", "max-SIZE: 100px", "min-SIZE: 1px; SPAN", "SPAN", "overflow: hidden; SPAN",
		"min-SIZE: min-content", "padding: 7px; min-SIZE: 1px", "margin: 9px; min-SIZE: 0",
	}
	// what ember still has otherwise, whatever the item (#1986)
	otherwise := map[string][]string{
		"columns, SIZE: max-content": {"fit-content(300px)"},
		"columns, float: left":       {"1fr", "4fr 1fr", "0.5fr", "minmax(0, 1fr)", "1fr auto", "50px 1fr"},
		"rows, SIZE: min-content":    {"0.5fr", "fit-content(300px)", "minmax(auto, 300px)"},
		"rows, SIZE: max-content":    {"0.5fr", "fit-content(300px)", "minmax(auto, 300px)"},
		"rows, float: left":          {"0.5fr", "fit-content(300px)", "minmax(auto, 300px)"},
		"rows, grid":                 {"0.5fr", "fit-content(300px)", "minmax(auto, 300px)"},
	}
	for _, axis := range []struct{ name, size, tracks, span string }{
		{"columns", "width", "grid-template-columns", "grid-column: span 2"},
		{"rows", "height", "grid-template-rows", "grid-row: span 2"},
	} {
		words := strings.NewReplacer("SIZE", axis.size, "SPAN", axis.span)
		for _, way := range []string{"SIZE: min-content", "SIZE: max-content", "float: left", "grid"} {
			name := axis.name + ", " + way
			t.Run(name, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; }
					.room { width: 1000px; height: 1000px; overflow: hidden; }
					.outer { display: grid; ` + axis.tracks + `: 1fr 5fr; }
					.outer > .grid { ` + strings.TrimSuffix(axis.span, "span 2") + `2; }
					.grid { display: grid; }
					.wide { width: 20px; height: 20px; ` + axis.size + `: 2000px; }
				`))
				for _, track := range tracks {
					if slices.Contains(otherwise[name], track) {
						continue
					}
					for _, item := range items {
						how := axis.tracks + ": " + track
						room := html.Div(ui.Class("room"))
						if way == "grid" {
							room.AddClass("outer")
						} else {
							how += "; " + words.Replace(way)
						}
						wide := html.Div(ui.Class("wide"))
						held := html.Div(css.Style(words.Replace(item)), wide)
						d.Body().Append(room)
						room.Append(html.Div(ui.Class("grid"), css.Style(how), held))
					}
				}

				uichrome.Match(t, d, geom.V2(1200, 800))
			})
		}
	}
}

// TestAGridInAGridShrinksWithItsItemsAsInChrome lays out the pages of ember#1980: a side bar
// beside a page that is a grid itself, whose text says that it may shrink.
func TestAGridInAGridShrinksWithItsItemsAsInChrome(t *testing.T) {
	wide := func() *ui.Node { return html.Div(ui.Class("wide")) }
	first := map[string]func() *ui.Node{
		"min-width: 1px":   wide,
		"min-width: 0":     wide,
		"overflow: hidden": wide,
		"":                 wide,
		"min-width: 1px; ": func() *ui.Node { return html.Div(css.Style("overflow: auto"), wide()) },
		"min-width: 1px;":  func() *ui.Node { return html.Pre(css.Style("overflow: auto"), html.Span(ui.Class("line"))) },
	}
	pages := []string{
		"display: grid; grid-template-columns: 4fr 1fr",
		"display: grid; grid-template-columns: minmax(0, 4fr) 1fr",
		"display: grid; grid-template-columns: auto 100px",
		"display: block",
		"display: flex",
		"display: flex; flex-wrap: wrap",
		"display: flex; flex-direction: column",
		"display: inline-grid; grid-template-columns: 4fr 1fr",
	}
	d := usual.Document(css.CSS(`
		body { margin: 0; }
		.outer { display: grid; width: 1000px; grid-template-columns: 1fr 5fr; overflow: hidden; }
		.wide { width: 2000px; height: 10px; }
		pre { margin: 0; }
		.line { display: inline-block; width: 1445px; height: 20px; }
		.short { width: 9px; height: 20px; }
	`))
	for style, content := range first {
		for _, page := range pages {
			d.Body().Append(html.Div(ui.Class("outer"),
				html.Div(html.Div(ui.Class("short"))),
				html.Main(css.Style(page),
					html.Div(css.Style(style), content()),
					html.Div(html.Div(ui.Class("short"))),
				),
			))
		}
	}

	uichrome.Match(t, d, geom.V2(1200, 800))
}
