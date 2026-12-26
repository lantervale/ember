package main

import (
	_ "embed"
	"testing/fstest"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/world"
)

func structure() map[string]element {
	return map[string]element{
		"details": {details, 320},
		"summary": {summary, 240},
		"dialog":  {dialog, 232},
		"table":   {scores, 224},
		"thead":   {scores, 224},
		"tbody":   {scores, 224},
		"tr":      {scores, 224},
		"th":      {scores, 224},
		"td":      {scores, 224},
		"caption": {scores, 224},
		"tfoot":   {scores, 224},
		"img":     {img, 136},
		"picture": {picture, 136},
		"source":  {picture, 136},
		"svg":     {svg, 96},
		"hr":      {hr, 152},
		"canvas":  {canvas, 232},
		"iframe":  {iframe, 336},
	}
}

// panel.png is a framed 24×24 panel, the img element's picture.
//
//go:embed panel.png
var panelPNG []byte

// pictures are the files a page's img elements name.
func pictures() fstest.MapFS {
	return fstest.MapFS{"panel.png": {Data: panelPNG}}
}

// details is a quest log: one quest open, one closed.
func details(*ui.Document) *ui.Node {
	return html.Div(
		html.Details(ui.Open(),
			html.Summary(ui.Text("The old well")),
			html.P(ui.Text("Bring three buckets of water to the mill.")),
		),
		html.Details(
			html.Summary(ui.Text("Lost keys")),
			html.P(ui.Text("Find the keeper's keys in the crypt.")),
		),
	)
}

// summary is a closed inventory, its summary holding a count in emphasis.
func summary(*ui.Document) *ui.Node {
	return html.Details(
		html.Summary(ui.Text("Inventory "), html.Em(ui.Text("12 of 20 slots"))),
		html.P(ui.Text("A rope, a lantern, three apples.")),
	)
}

// dialog is a quit dialog shown open over the page.
func dialog(d *ui.Document) *ui.Node {
	quit := html.Dialog(ui.ID("quit"),
		html.P(ui.Text("Quit to the title screen?")),
		html.Button(ui.Text("Stay"), ui.Attr("formmethod", "dialog"), ui.Value("stay")),
		ui.Text(" "),
		html.Button(ui.Text("Quit"), ui.Attr("formmethod", "dialog"), ui.Value("quit")),
	)
	d.Show(quit)
	return quit
}

// scores is a score table: a grid, sorted by a press on a header, by Score
// now, under its caption, Player spanning both header rows and Run its two
// columns, with the totals in its footer.
func scores(*ui.Document) *ui.Node {
	row := func(name, score, time string) *ui.Node {
		return html.Tr(html.Td(ui.Text(name)), html.Td(ui.Text(score)), html.Td(ui.Text(time)))
	}
	return html.Table(ui.Attr("role", "grid"),
		html.Caption(ui.Text("Arena, week 12")),
		html.Thead(
			html.Tr(
				html.Th(ui.Text("Player"), ui.Attr("rowspan", "2")),
				html.Th(ui.Text("Run"), ui.Attr("colspan", "2")),
			),
			html.Tr(
				html.Th(ui.Text("Score"), ui.Attr("aria-sort", "descending")),
				html.Th(ui.Text("Time"), ui.Attr("aria-sort", "none")),
			),
		),
		html.Tbody(
			row("Ayla", "4210", "12:40"),
			row("Bram", "3875", "11:02"),
			row("Corin", "2950", "9:18"),
		),
		html.Tfoot(row("Total", "11035", "33:00")),
	)
}

// img is the panel picture at its own size and drawn three times larger.
func img(*ui.Document) *ui.Node {
	return html.Div(
		html.Img(ui.Attr("src", "panel.png"), ui.Attr("alt", "A panel")),
		ui.Text(" "),
		html.Img(ui.Attr("src", "panel.png"), css.Style("width: 72px; image-rendering: pixelated")),
	)
}

// picture is the panel its window's width chooses: through a source
// offering it at half a pixel a point where the window is wide, so
// drawn twice its size, else the img's own.
func picture(*ui.Document) *ui.Node {
	return html.Picture(
		html.Source(ui.Attr("media", "(min-width: 100px)"), ui.Attr("srcset", "panel.png 0.5x")),
		html.Img(ui.Attr("src", "panel.png"), ui.Attr("alt", "A panel"), css.Style("image-rendering: pixelated")),
	)
}

// svg is a compass drawn in the page, in the colour of its text, small
// and large.
func svg(*ui.Document) *ui.Node {
	const compass = `<circle cx="12" cy="12" r="10" fill="none" stroke="currentColor" stroke-width="2"/>` +
		`<path d="M12 4l3 8-3 8-3-8z" fill="currentColor"/>`
	return html.Div(css.Style("color: #e0a040"),
		html.Svg(compass, ui.Attr("viewBox", "0 0 24 24"), ui.Attr("width", "24")),
		ui.Text(" "),
		html.Svg(compass, ui.Attr("viewBox", "0 0 24 24"), css.Style("width: 72px; color: #7fb0d8")),
	)
}

// iframe is a help page in a frame: a Document of its own, laid out in
// the frame's box and scrolled there.
func iframe(*ui.Document) *ui.Node {
	help := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		ui.ScrollingViewport(),
		css.CSS(`
		html { background-color: #1d2129; color: #d8d2c4; }
		body { margin: 12px; }
		h3 { margin: 0 0 8px; color: #e0a040; }
		p { margin: 0 0 8px; }`),
	)
	help.Body().Append(
		html.H3(ui.Text("How to play")),
		html.P(ui.Text("Light the lantern before the stairs. The dark takes a heart a minute.")),
		html.P(ui.Text("Slimes fear the light: keep them at the edge of it and they stay there.")),
		html.P(ui.Text("Doors with a rune open to the key of the same colour, found a floor above.")),
		html.Button(ui.Text("Got it")),
	)
	return html.Iframe(help, ui.ID("help"), ui.Attr("height", "160"))
}

// hr is a pause menu split in two by a rule.
func hr(*ui.Document) *ui.Node {
	return html.Div(css.Style("width: 120px"),
		html.Div(ui.Text("Resume")),
		html.Div(ui.Text("Settings")),
		html.Hr(),
		html.Div(ui.Text("Quit")),
	)
}

// canvas is a minimap: rooms drawn by the game, a marker where the pointer
// is, drawn again each frame by Pointer.
func canvas(d *ui.Document) *ui.Node {
	var minimap *ui.Node
	minimap = html.Canvas(func(c *twod.Canvas) {
		c.Rect(geom.Rect{W: c.Size().X, H: c.Size().Y}, color.Hex("#1d2129"))
		rooms := []geom.Rect{
			{X: 20, Y: 20, W: 70, H: 50}, {X: 110, Y: 30, W: 60, H: 90}, {X: 30, Y: 90, W: 60, H: 40},
		}
		for _, room := range rooms {
			c.Rect(room, color.Hex("#5a4a30"))
		}
		if at, ok := d.PointerOn(minimap); ok {
			c.Circle(at, 5, color.Hex("#e0a040"))
		}
	}, ui.ID("minimap"), ui.Attr("width", "200"), ui.Attr("height", "150"))
	return minimap
}

// Pointer has the minimap drawn again each frame, so its marker follows
// the pointer; a canvas left alone keeps its last drawing.
type Pointer struct{ doc *ui.Document }

func (p *Pointer) Update(world.Frame) {
	if minimap := p.doc.ByID("minimap"); minimap != nil {
		p.doc.Invalidate(minimap)
	}
}
