package main

import (
	"log"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// settings is a small settings screen: a heading, a form and two buttons.
func settings(*gallery) *ui.Node {
	return kit.Panel(screen(),
		html.H2(ui.Text("Settings"), ui.Styled(margins(0, 0, 12, 0))),
		kit.Form(
			kit.Field("Name", kit.TextInput("Ayla", ui.ID("name"))),
			kit.Field("Volume", kit.Slider(60, ui.ID("volume"))),
			kit.Field("Music", kit.Switch("", ui.ID("music"), ui.Checked(true))),
		),
		kit.Row(kit.Gap(8), kit.JustifyEnd(), ui.Styled(style.MarginTop(style.Px(12))),
			kit.Button("Cancel"),
			kit.Button("Save", kit.Primary(), ui.ID("save")),
		),
	)
}

// styled is plain elements given their look each in Go, by ui.Styled.
func styled(*gallery) *ui.Node {
	columns := style.Tracks(
		style.TrackOf(style.Px(48)),
		style.Fr(1),
	)
	grid := ui.Styled(
		card(),
		style.Width(style.Px(280)),
		style.Display(style.DisplayGrid),
		style.GridTemplateColumns(columns),
		style.RowGap(style.Px(4)),
		style.ColumnGap(style.Px(12)),
		style.AlignItems(style.AlignCenter),
	)
	sun := sized(
		48,
		48,
		style.GridRow(style.Span(2), style.AutoLine),
		style.BorderRadius(style.Px(24)),
		style.BackgroundColor(style.Hex(gold)),
	)

	return html.Div(
		grid,
		html.Div(sun),
		html.Strong(ui.Text("Ember Quest"), inked(cream, 18)),
		html.Span(ui.Text("Area 2 · 1.5k to home"), inked(dim, 13)),
	)
}

// floated is a quest's text going round what floats: a portrait on the
// left, a tip on the right, each paragraph's first line indented, and a
// reward that clears them both.
func floated(*gallery) *ui.Node {
	quest := ui.Styled(
		written(),
		style.Display(style.DisplayFlowRoot),
		style.TextIndent(style.Px(16)),
	)
	portrait := sized(
		64,
		64,
		style.Float(style.FloatLeft),
		margins(2, 12, 6, 0),
		style.BorderRadius(style.Px(8)),
		style.BackgroundColor(style.Hex(gold)),
	)
	tip := ui.Styled(
		style.Float(style.FloatRight),
		style.Width(style.Px(96)),
		margins(2, 0, 6, 12),
		style.PaddingXY(style.Px(8), style.Px(6)),
		style.BorderRadius(style.Px(6)),
		style.BackgroundColor(style.Hex("#3a4152")),
		style.Color(style.Hex(dim)),
		style.FontSize(style.Px(12)),
		style.TextIndent(style.Px(0)),
	)
	reward := ui.Styled(
		style.Clear(style.ClearBoth),
		style.PaddingTop(style.Px(6)),
		style.BorderTop(style.Px(1), style.BorderSolid, style.Hex(seam)),
		style.Color(style.Hex(cream)),
		style.TextIndent(style.Px(0)),
	)
	paragraph := ui.Styled(margins(0, 0, 6, 0))

	return html.Div(
		quest,
		html.Div(ui.ID("portrait"), portrait),
		html.P(ui.ID("first"), paragraph, ui.Text("The lamplighter of Lantervale has lost her ember. "+
			"She last had it at the mill, before the fog came down from the hills and the road went dark. "+
			"Find it before the night bell, and the lamps of the old bridge will burn again.")),
		html.Div(ui.ID("tip"), tip, ui.Text("Tip: the miller only talks after dusk, and never for free.")),
		html.P(ui.ID("second"), paragraph, ui.Text("Ask at the mill first.")),
		html.Div(
			ui.ID("reward"),
			reward,
			html.Strong(ui.Text("Reward")),
			ui.Text(" · 40 gold and a lit lantern"),
		),
	)
}

// columned is a traveller's journal in two columns with a rule between
// them: the entries are cut between lines, the one that avoids a break
// inside kept whole.
func columned(*gallery) *ui.Node {
	journal := ui.Styled(
		written(),
		style.ColumnCount(2),
		style.ColumnGap(style.Px(24)),
		style.ColumnRuleWidth(style.Px(1)),
		style.ColumnRuleStyle(style.BorderSolid),
		style.ColumnRuleColor(style.Hex(seam)),
	)
	apart := ui.Styled(margins(0, 0, 8, 0))
	whole := ui.Styled(style.BreakInside(style.BreakInsideAvoid))
	day := func(name string) *ui.Node {
		return html.Strong(ui.Text(name), ui.Styled(style.Color(style.Hex(cream))))
	}

	return html.Div(
		ui.ID("journal"),
		journal,
		html.P(
			ui.ID("monday"),
			apart,
			day("Monday."),
			ui.Text(" Left the mill at dawn with the lamplighter's map. The fog sat low on the "+
				"road, and the old bridge was dark from end to end."),
		),
		html.P(
			ui.ID("tuesday"),
			apart,
			day("Tuesday."),
			ui.Text(" The miller would not talk before dusk. Waited by the weir, counted "+
				"herons, and paid him two gold for a story about the hills."),
		),
		html.P(
			ui.ID("wednesday"),
			apart,
			whole,
			day("Wednesday."),
			ui.Text(" Found the ember under the third arch, still warm. The lamps burn again."),
		),
	)
}

// generated is a journal's contents drawn by pseudo-elements: chapters and
// their parts numbered by counters, a page count from an attribute, a
// bar down the side from an empty ::before, markers of the sheet's own
// and a quotation in the marks its quotes property names.
func generated(*gallery) *ui.Node {
	return html.Div(
		ui.ID("contents"),
		html.H4(ui.ID("road"), ui.Attr("data-pages", "12"), ui.Text("The road")),
		html.Ol(html.Li(ui.ID("mill"), ui.Text("Leaving the mill")), html.Li(ui.Text("The dark bridge"))),
		html.H4(ui.ID("hills"), ui.Text("The hills")),
		html.Ol(html.Li(ui.ID("miller"), ui.Text("The miller's story")), html.Li(ui.Text("Under the third arch"))),
		html.Ul(html.Li(ui.ID("note"), ui.Text("He said "), html.Q(ui.ID("said"), ui.Text("never for free")), ui.Text("."))),
	)
}

// selection is a letter the player selects and copies: its text takes a
// selection where the kit's takes none, in the sheet's ::selection
// colours, the password whole or not at all, the seal never. It opens
// with a part selected by the game.
func selection(g *gallery) *ui.Node {
	first := html.P(ui.ID("greeting"), ui.Text("Aldric, the crypt under the mill is open again."))
	second := html.P(ui.Text("Say "), html.Code(ui.ID("password"), ui.Text("ember and ash")),
		ui.Text(" at the third arch and the keeper lets you through."))
	g.doc.Select(ui.Position{Node: first.Children()[0], Offset: 12}, ui.Position{Node: second.Children()[2], Offset: 18})
	ui.OnSelectionChange(func() { log.Printf("selected %q", g.doc.Selection().Text) }).Apply(g.doc.Body())
	return html.Div(ui.ID("letter"), first, second, html.P(ui.Class("seal"), ui.Text("Sealed by the miller")))
}

// mapCanvas is the canvas element: a map of rooms drawn by the game, and a
// marker where the pointer is, which Pointer redraws each frame.
func mapCanvas(g *gallery) *ui.Node {
	d := g.doc
	framed := ui.Styled(
		style.Border(style.Px(1), style.BorderSolid, style.Hex(brass)),
		style.BorderRadius(style.Px(6)),
	)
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
	}, ui.ID("minimap"), ui.Attr("width", "200"), ui.Attr("height", "150"),
		framed)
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
