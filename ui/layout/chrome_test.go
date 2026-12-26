//go:build chrome

package layout_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/style"
)

const sentence = "The quick brown fox jumps over the lazy dog, then naps in the warm afternoon sun."

func page(nodes ...*ui.Node) *ui.Document {
	d := usual.Document()
	d.Body().Append(nodes...)
	return d
}

// numberGrid is a kit.Grid of a header and four rows of labels and a
// NumberField, rows centred in one and on their baseline in the other.
func numberGrid() *ui.Document {
	sheet := ".x, .y { column-gap: 12px; row-gap: 4px; } .x { align-items: center; }"
	d := usual.Document(kit.Theme(), css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	for _, class := range []string{"x", "y"} {
		widest := style.TrackOf(style.MaxContent)
		columns := kit.Columns(
			widest,
			style.Fr(1),
			style.TrackOf(style.Px(64)),
			widest,
			widest,
			widest,
		)
		g := kit.Grid(6, ui.Class(class), columns)
		for _, h := range []string{"Weapon", "Stat", "Value", "Min", "Max", "Step"} {
			g.Append(kit.Label(h))
		}
		for i := range 4 {
			g.Append(kit.Label(fmt.Sprint("Bow ", i)), kit.Label("damage"),
				kit.NumberField(float64(10+i)), kit.Label("1"), kit.Label("99"), kit.Label("1"))
		}
		d.Body().Append(ui.Div(css.Style("width: 460px; margin-bottom: 12px"), g))
	}
	return d
}

// squeezedGrid is a kit.Grid of labels and NumberFields at the top of a
// scrolling flex column whose content overflows it, as a debug panel's
// body holds it.
func squeezedGrid() *ui.Document {
	sheet := `.body { display: flex; flex-direction: column; height: 150px; overflow-y: auto; gap: 4px; width: 300px; }
.slots { column-gap: 12px; row-gap: 4px; }
.fill { width: 100%; }`
	d := usual.Document(kit.Theme(), css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	widest := style.TrackOf(style.MaxContent)
	columns := kit.Columns(
		widest,
		style.Fr(1),
		style.TrackOf(style.Px(64)),
	)
	g := kit.Grid(3, columns, ui.Class("slots"))
	for i := range 4 {
		g.Append(kit.Label(fmt.Sprint(i)), kit.Label("Bow"), kit.NumberField(float64(i), ui.Class("fill")))
	}
	d.Body().Append(ui.Div(ui.Class("body"), g, ui.Div(css.Style("height: 400px; flex: none"))))
	return d
}

func TestLayoutMatchesChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"a paragraph wraps": page(
			ui.Div(css.Style("width: 120px; padding: 4px"), ui.P(ui.Text(sentence))),
		),
		"line heights": page(
			ui.P(css.Style("width: 150px; line-height: 1.5"), ui.Text(sentence)),
			ui.P(css.Style("width: 150px; line-height: 30px"), ui.Text(sentence)),
		),
		"spans in a line": page(
			ui.P(css.Style("width: 160px"), ui.Text("Some "),
				ui.Span(css.Style("font-size: 24px"), ui.Text("large")), ui.Text(" and small words that wrap.")),
		),
		"nowrap with an ellipsis": page(
			ui.Div(css.Style("width: 100px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis"), ui.Text(sentence)),
		),
		"a flex toolbar": page(
			ui.Div(css.Style("display: flex; gap: 8px; align-items: center; width: 300px; padding: 6px"),
				ui.Span(ui.Text("Name")),
				ui.Div(css.Style("flex: 1; height: 20px")),
				ui.Button(css.Style("padding: 4px 8px; border: 1px solid #888"), ui.Text("Save")),
			),
		),
		"flex items shrink and wrap": page(
			ui.Div(css.Style("display: flex; flex-wrap: wrap; gap: 4px 10px; width: 200px"),
				ui.Span(ui.Text("alpha")), ui.Span(ui.Text("beta gamma")), ui.Span(ui.Text("delta")),
				ui.Span(ui.Text("epsilon zeta eta")), ui.Span(ui.Text("theta")),
			),
			ui.Div(css.Style("display: flex; width: 150px"),
				ui.Div(css.Style("flex: 1 1 100px; min-width: 0"), ui.Text(sentence)),
				ui.Div(css.Style("flex: 0 0 60px"), ui.Text("fixed")),
			),
		),
		"a grid of names and values": page(
			ui.Div(css.Style("display: grid; grid-template-columns: max-content 1fr; gap: 6px 12px; width: 260px; padding: 8px"),
				ui.Span(ui.Text("name")),
				ui.Div(css.Style("min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis"),
					ui.Text("grass_corner_north_east_long")),
				ui.Span(ui.Text("solid")), ui.Div(ui.Text("true")),
				ui.Span(ui.Text("occluder group")), ui.Div(ui.Text(sentence)),
			),
		),
		"a grid with fixed, auto and fr tracks": page(
			ui.Div(css.Style("display: grid; grid-template-columns: 80px auto 1fr 2fr; "+
				"grid-auto-rows: minmax(30px, auto); width: 400px"),
				ui.Div(ui.Text("one")), ui.Div(ui.Text("two words")), ui.Div(ui.Text("three")), ui.Div(ui.Text(sentence)),
				ui.Div(css.Style("grid-column: span 2"), ui.Text("spanning two columns")), ui.Div(ui.Text("six")),
			),
		),
		"inline blocks wrap": page(
			ui.Div(css.Style("width: 150px"),
				ui.Button(css.Style("padding: 4px 8px"), ui.Text("One")), ui.Text(" "),
				ui.Button(css.Style("padding: 4px 8px"), ui.Text("Two")), ui.Text(" "),
				ui.Button(css.Style("padding: 4px 8px"), ui.Text("Three")), ui.Text(" "),
				ui.Button(css.Style("padding: 4px 8px"), ui.Text("Four")),
			),
		),
		"out-of-flow boxes inside spans": page(
			ui.Div(css.Style("position: relative; width: 220px; padding: 6px"),
				ui.P(ui.Text("Lead words "),
					ui.Span(ui.Text("then a plain span"),
						ui.Span(css.Style("position: absolute; width: 8px; height: 8px")), ui.Text(" goes on")),
					ui.Text(" and "),
					ui.Span(css.Style("position: relative; padding: 0 4px"), ui.Text("a positioned span that wraps"),
						ui.Span(css.Style("position: absolute; right: 0; bottom: 0; width: 6px; height: 6px")),
						ui.Span(css.Style("position: absolute; top: 0; left: 0; width: 6px; height: 6px")),
						ui.Text(" across lines")),
				),
			),
		),
		"auto scrollers make room for their bars": page(
			ui.Div(css.Style("overflow: auto; width: 160px; height: 60px"), ui.P(ui.Text(sentence))),
			ui.Div(css.Style("overflow: auto; width: 160px; height: 60px"), ui.P(ui.Text("Fits."))),
			ui.Div(css.Style("overflow: auto; width: 160px; height: 60px"), ui.Div(css.Style("width: 150px; height: 100px"))),
			ui.Div(css.Style("overflow-y: auto; overflow-x: hidden; width: 160px; height: 60px; display: flex; "+
				"flex-direction: column"),
				ui.Div(css.Style("flex: none; height: 30px")), ui.Div(css.Style("flex: none; height: 40px"))),
			ui.Div(css.Style("overflow: auto; width: 160px; height: 60px; display: grid; grid-template-columns: 1fr 1fr"),
				ui.Div(css.Style("height: 50px")), ui.Div(css.Style("height: 50px")), ui.Div(css.Style("height: 50px"))),
		),
		"fixed boxes as tall as their content at their clamped width": func() *ui.Document {
			box := func(style string) *ui.Node {
				return ui.Div(css.Style("position: fixed; inset: 0; margin: auto; height: fit-content; "+
					"padding: 18px 20px 16px; display: flex; flex-direction: column; gap: 8px; border: 1px solid #000; "+style),
					ui.Div(css.Style("height: 40px")), ui.P(css.Style("margin: 0"), ui.Text(sentence)))
			}
			return page(box("width: fit-content; min-width: 300px; max-width: 360px"),
				box("min-width: 200px; max-width: 260px; top: 20px; bottom: auto"))
		}(),
		"tall controls align by their centred text's baseline": page(
			ui.Div(css.Style("display: flex; align-items: baseline; gap: 8px"),
				ui.Span(css.Style("font-size: 12px"), ui.Text("Show")),
				ui.Select(css.Style("height: 30px; box-sizing: border-box"), ui.Option(ui.Text("Tilesets"))),
				ui.Input(css.Style("height: 30px; box-sizing: border-box")),
				ui.Button(css.Style("height: 30px; box-sizing: border-box"), ui.Text("Open")),
			),
		),
		"absolutely positioned boxes": page(
			ui.Div(css.Style("position: relative; width: 200px; height: 100px; border: 2px solid #000"),
				ui.Div(css.Style("position: absolute; right: 10px; bottom: 10px; width: 50px; height: 20px")),
				ui.Div(css.Style("position: absolute; top: 10px; left: 10px"), ui.Text("label")),
				ui.Div(css.Style("position: absolute; top: 40px; left: 20px; right: 20px"), ui.Text(sentence)),
			),
		),
		"a root narrower than the viewport centred by its auto margins": styled(
			"html { width: 300px; margin: 0 auto; } body { margin: 0; }", ui.Div(css.Style("height: 40px"))),
		"a root table centred by its auto margins": styled(
			"html { display: table; margin: 0 auto 0 0; margin-left: auto; } body { display: table-cell; margin: 0; }",
			ui.Div(css.Style("width: 120px; height: 40px"))),
		"block margins collapse": page(
			ui.Div(
				ui.Div(css.Style("margin: 10px 0"), ui.Div(css.Style("margin-top: 20px; height: 10px"))),
				ui.Div(css.Style("margin-top: 5px; height: 10px")),
				ui.Div(css.Style("max-height: 20px"), ui.Div(css.Style("height: 30px; margin-bottom: 12px"))),
				ui.Div(css.Style("max-height: 40px"), ui.Div(css.Style("height: 30px; margin-bottom: 12px"))),
				ui.Div(css.Style("height: 10px")),
				ui.Div(css.Style("border-bottom: 10px solid"), ui.Div(css.Style("margin: 16px 0"))),
				ui.Div(css.Style("border-bottom: 10px solid"), ui.Div(ui.Div(css.Style("margin: 7px 0")),
					ui.Div(css.Style("margin: 12px 0")))),
				ui.Div(css.Style("border-bottom: 10px solid; margin-top: 4px"), ui.Div(css.Style("margin: 8px 0")),
					ui.Div(css.Style("height: 5px"))),
			),
		),
		"order in flex and grid": page(
			ui.Div(css.Style("display: flex; gap: 6px; width: 300px"),
				ui.Span(css.Style("order: 2"), ui.Text("last")),
				ui.Span(ui.Text("first")),
				ui.Span(css.Style("order: 1"), ui.Text("middle")),
			),
			ui.Div(css.Style("display: grid; grid-template-columns: 1fr 1fr; width: 200px"),
				ui.Div(css.Style("order: 1"), ui.Text("b")),
				ui.Div(ui.Text("a")),
				ui.Div(css.Style("order: -1; grid-column: 2"), ui.Text("c")),
			),
		),
		"sticky boxes": page(
			ui.Div(css.Style("width: 200px; height: 100px; overflow: hidden"),
				ui.Div(css.Style("height: 30px")),
				ui.Div(css.Style("position: sticky; top: 0; height: 10px")),
				ui.Div(css.Style("height: 150px")),
				ui.Div(css.Style("position: sticky; bottom: 4px; height: 20px")),
			),
		),
		"an input with a value": page(
			ui.Div(ui.Text("Name "), ui.Input(ui.Value("Heron of Alexandria and a value longer than the box"))),
		),
		"an empty input with a placeholder": page(
			ui.Div(ui.Input(ui.Placeholder("Search tiles"))),
			ui.Div(ui.Input(css.Style("font-size: 24px; width: 120px"), ui.Placeholder("Big"))),
		),
		"inputs that are buttons": page(
			ui.Div(ui.Input(ui.Type("submit"), ui.Attr("value", "Search the crypt")), ui.Input(ui.Type("submit")),
				ui.Input(ui.Type("reset")), ui.Input(ui.Type("button"), ui.Attr("value", "x")), ui.Input(ui.Type("button"))),
			ui.Div(css.Style("text-align: center"),
				ui.Input(ui.Type("submit"), css.Style("height: 30px; font-size: 15px"), ui.Attr("value", "Search")),
				ui.Input(ui.Type("button"), css.Style("width: 120px"), ui.Attr("value", "wide"))),
		),
		"a select with three options": page(
			ui.Div(ui.Select(
				ui.Option(ui.Text("grass")),
				ui.Option(ui.Selected(), ui.Text("deep water")),
				ui.Option(ui.Text("sand")),
			)),
		),
		"a select's placeholder counts in its width": page(
			ui.Div(ui.Select(ui.Placeholder("+ Add an object to the tile"),
				ui.Option(ui.Text("body")), ui.Option(ui.Text("shadow")))),
			ui.Div(ui.Select(ui.Placeholder("+ Add an object to the tile"),
				ui.Option(ui.Selected(), ui.Text("body")), ui.Option(ui.Text("shadow")))),
		),
		"a textarea of three lines": page(
			ui.Div(ui.Textarea(ui.Text("First line\nSecond line\nThird line"))),
			ui.Div(ui.Textarea(ui.Attr("rows", "3"), css.Style("width: 200px"), ui.Text(sentence))),
		),
		"controls centre their text": page(
			ui.Div(
				ui.Button(css.Style("height: 32px; padding: 3px"), ui.Text("Delete")),
				ui.Input(css.Style("height: 32px; padding: 3px"), ui.Value("value")),
				ui.Select(css.Style("height: 32px; padding: 3px"), ui.Option(ui.Text("choice"))),
			),
			ui.Div(
				ui.Button(css.Style("padding: 3px"), ui.Text("Delete")),
				ui.Input(css.Style("padding: 3px"), ui.Value("value")),
				ui.Select(css.Style("padding: 3px"), ui.Option(ui.Text("choice"))),
			),
		),
		"a scroll container's gutter": page(
			ui.Div(css.Style("width: 100px; height: 50px; overflow-y: scroll"), ui.Div(css.Style("height: 10px"))),
			ui.Div(css.Style("width: 100px; height: 50px; overflow: scroll"), ui.Div(css.Style("height: 10px"))),
		),
		"border-spacing": page(
			ui.Table(css.Style("border-spacing: 4px 0"), ui.Tbody(
				ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("Name")), ui.Td(css.Style("padding: 1px"), ui.Text("walls.tsj"))),
				ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("Size")), ui.Td(css.Style("padding: 1px"), ui.Text("24 KB"))),
			)),
			ui.Table(css.Style("border-spacing: 0; width: 240px"), ui.Tbody(
				ui.Tr(ui.Td(css.Style("padding: 4px 8px"), ui.Text("crypt")),
					ui.Td(css.Style("padding: 4px 8px"), ui.Text("folder"))),
				ui.Tr(ui.Td(css.Style("padding: 4px 8px"), ui.Text("props.tsj")),
					ui.Td(css.Style("padding: 4px 8px"), ui.Text("9 KB"))),
			)),
		),
		"a sized column takes no extra": page(
			ui.Table(css.Style("width: 360px"), ui.Tbody(
				ui.Tr(ui.Td(css.Style("padding: 4px 8px"), ui.Text("walls.tsj")),
					ui.Td(css.Style("padding: 4px 8px; width: 70px"), ui.Text("24 KB")),
					ui.Td(css.Style("padding: 4px 8px; width: 90px"), ui.Text("Tileset"))),
			)),
		),
		"tables": page(
			ui.Table(
				ui.Thead(ui.Tr(
					ui.Td(css.Style("padding: 1px"), ui.Text("Name")),
					ui.Td(css.Style("padding: 1px"), ui.Text("Value")),
				)),
				ui.Tbody(
					ui.Tr(
						ui.Td(css.Style("padding: 1px"), ui.Text("solid")),
						ui.Td(css.Style("padding: 1px"), ui.Text("true")),
					),
					ui.Tr(
						ui.Td(css.Style("padding: 1px"), ui.Text("occluder group")),
						ui.Td(css.Style("padding: 1px; height: 40px"), ui.Text("walls")),
					),
				),
			),
			ui.Div(css.Style("width: 160px"),
				ui.Table(ui.Tbody(ui.Tr(
					ui.Td(css.Style("padding: 1px"), ui.Text(sentence)),
					ui.Td(css.Style("padding: 1px"), ui.Text("short")),
				))),
			),
			ui.Table(css.Style("width: 400px; padding: 4px; border: 1px solid #000"), ui.Tbody(ui.Tr(
				ui.Td(css.Style("padding: 1px"), ui.Text("narrow")),
				ui.Td(css.Style("padding: 1px"), ui.Text("a wider cell")),
			))),
		),
		"cells spanning columns and rows": page(
			ui.Table(ui.Tbody(
				ui.Tr(ui.Td(ui.Attr("colspan", "2"), css.Style("padding: 1px"), ui.Text("a heading across two columns")),
					ui.Td(css.Style("padding: 1px"), ui.Text("x"))),
				ui.Tr(ui.Td(ui.Attr("rowspan", "2"), css.Style("padding: 1px; height: 60px"), ui.Text("tall")),
					ui.Td(css.Style("padding: 1px"), ui.Text("one")), ui.Td(css.Style("padding: 1px"), ui.Text("two"))),
				ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("three")), ui.Td(css.Style("padding: 1px"), ui.Text("four"))),
			)),
			ui.Div(css.Style("width: 200px"),
				ui.Table(ui.Tbody(
					ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("a")),
						ui.Td(css.Style("padding: 1px"), ui.Text("b")), ui.Td(css.Style("padding: 1px"), ui.Text("c"))),
					ui.Tr(ui.Td(ui.Attr("colspan", "3"), css.Style("padding: 1px"), ui.Text(sentence))),
				)),
			),
		),
		"a fixed table": page(
			ui.Table(css.Style("table-layout: fixed; width: 300px"), ui.Tbody(
				ui.Tr(ui.Td(css.Style("width: 80px; padding: 1px"), ui.Text("name")),
					ui.Td(css.Style("padding: 1px"), ui.Text("value")), ui.Td(css.Style("padding: 1px"), ui.Text("kind"))),
				ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("a much longer name than the column")),
					ui.Td(css.Style("padding: 1px"), ui.Text("v")), ui.Td(css.Style("padding: 1px"), ui.Text("k"))),
			)),
			ui.Table(css.Style("table-layout: fixed; width: 260px; border-spacing: 4px"), ui.Tbody(
				ui.Tr(ui.Td(ui.Attr("colspan", "2"), css.Style("width: 120px; padding: 1px"), ui.Text("wide")),
					ui.Td(css.Style("padding: 1px"), ui.Text("rest"))),
				ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("a")),
					ui.Td(css.Style("padding: 1px"), ui.Text("b")), ui.Td(css.Style("padding: 1px"), ui.Text("c"))),
			)),
		),
		"captions above and below": page(
			ui.Table(css.Style("border-spacing: 4px"), ui.Caption(ui.Text("Scores this week")),
				ui.Tbody(ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("Ada")), ui.Td(css.Style("padding: 1px"), ui.Text("12")))),
			),
			ui.Table(css.Style("border-spacing: 4px; caption-side: bottom"),
				ui.Caption(css.Style("padding: 2px"), ui.Text("a caption longer than the table it sits under")),
				ui.Tbody(ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("Bo")), ui.Td(css.Style("padding: 1px"), ui.Text("7")))),
			),
		),
		"a footer group written first": page(
			ui.Table(
				ui.Tfoot(ui.Tr(
					ui.Td(css.Style("padding: 1px"), ui.Text("total")),
					ui.Td(css.Style("padding: 1px"), ui.Text("19")),
				)),
				ui.Thead(ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("name")),
					ui.Td(css.Style("padding: 1px"), ui.Text("score")))),
				ui.Tbody(ui.Tr(ui.Td(css.Style("padding: 1px"), ui.Text("Ada")), ui.Td(css.Style("padding: 1px"), ui.Text("12")))),
			),
		),
		"a shrink-to-fit box whose body scrolls": page(
			ui.Div(css.Style("position: absolute; left: 20px; top: 40px; display: flex; flex-direction: column; "+
				"min-width: 120px; max-height: 120px; border: 1px solid #000"),
				ui.Div(css.Style("overflow-y: auto; flex: 1; min-height: 0"),
					ui.P(css.Style("margin: 0; white-space: nowrap"), ui.Text(sentence)),
					ui.P(css.Style("margin: 0; white-space: nowrap"), ui.Text("two")), ui.P(css.Style("margin: 0"), ui.Text("three")),
					ui.P(css.Style("margin: 0"), ui.Text("four")), ui.P(css.Style("margin: 0"), ui.Text("five")),
					ui.P(css.Style("margin: 0"), ui.Text("six")), ui.P(css.Style("margin: 0"), ui.Text("seven")),
					ui.P(css.Style("margin: 0"), ui.Text("eight")),
				),
			),
		),
		"a grid of labels and number fields":            numberGrid(),
		"a grid of number fields in a scrolling column": squeezedGrid(),
		"aspect-ratio items flexed": page(
			ui.Div(css.Style("display: flex; align-items: flex-start; width: 32px; margin-bottom: 8px"),
				ui.Div(css.Style("width: 40px; min-width: 32px; flex-shrink: 1; aspect-ratio: 1; background-color: #888"))),
			ui.Div(css.Style("display: flex; width: 32px; height: 60px; margin-bottom: 8px"),
				ui.Div(css.Style("width: 40px; min-width: 32px; flex-shrink: 1; aspect-ratio: 1; background-color: #888"))),
			ui.Div(css.Style("display: flex; align-items: flex-start; width: 120px; margin-bottom: 8px"),
				ui.Div(css.Style("width: 20px; flex-grow: 1; aspect-ratio: 2; background-color: #888"))),
			ui.Div(css.Style("display: flex; flex-direction: column; align-items: flex-start; height: 32px; margin-bottom: 8px"),
				ui.Div(css.Style("height: 40px; min-height: 32px; flex-shrink: 1; aspect-ratio: 1; background-color: #888"))),
			ui.Div(css.Style("display: flex; flex-direction: column; height: 32px; width: 80px"),
				ui.Div(css.Style("height: 40px; min-height: 32px; flex-shrink: 1; aspect-ratio: 1; background-color: #888"))),
		),
		"a column with gaps and padding": page(
			ui.Div(css.Style("display: flex; flex-direction: column; gap: 4px; padding: 8px; width: 200px; "+
				"border: 1px solid #000"),
				ui.P(ui.Text("First paragraph.")),
				ui.P(ui.Text(sentence)),
				ui.Button(css.Style("align-self: flex-end; padding: 2px 6px"), ui.Text("OK")),
			),
		),
	}
	// Controls' default sizes are Chrome on macOS's, which ui follows;
	// Chrome on Linux and Windows sizes them by its own rules.
	controlSizes := map[string]bool{
		"an input with a value": true, "an empty input with a placeholder": true, "inputs that are buttons": true,
		"a select with three options": true, "a select's placeholder counts in its width": true,
		"a textarea of three lines": true, "controls centre their text": true,
		"tall controls align by their centred text's baseline": true,
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			if controlSizes[name] && runtime.GOOS != "darwin" {
				t.Skip("controls' default sizes are Chrome on macOS's")
			}
			if name == "a textarea of three lines" && os.Getenv("CI") != "" {
				t.Skip("a cols-sized textarea is a point narrower in the macOS runner's Chrome than on a desktop Mac")
			}
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// tilePNG is a 40×20 picture, for the replaced-element cases.
func tilePNG() []byte {
	m := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	for i := range m.Pix {
		m.Pix[i] = 0x80
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func TestImagesMatchChrome(t *testing.T) {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"s.css": {Data: []byte("")}, "tile.png": {Data: tilePNG()}}, "s.css"))
	src := ui.Attr("src", "tile.png")
	d.Body().Append(
		ui.P(ui.Text("natural "), ui.Img(src), ui.Text(" width "), ui.Img(src, css.Style("width: 80px")),
			ui.Text(" height "), ui.Img(src, css.Style("height: 10px")),
			ui.Text(" both "), ui.Img(src, css.Style("width: 30px; height: 30px")),
			ui.Text(" max "), ui.Img(src, css.Style("max-width: 20px")),
			ui.Text(" flat "), ui.Img(src, css.Style("width: 60px; height: 10px"))),
		ui.Div(css.Style("display: flex; gap: 4px"), ui.Img(src),
			ui.Img(src, css.Style("height: 30px")), ui.Img(src, css.Style("width: 50px"))),
	)
	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
