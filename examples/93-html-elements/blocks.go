package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func blocks() map[string]element {
	return map[string]element{
		"div":     {div, 240},
		"section": {section, 280},
		"header":  {header, 280},
		"footer":  {footer, 280},
		"nav":     {nav, 340},
		"main":    {mainElement, 280},
		"aside":   {aside, 322},
		"article": {article, 300},

		"blockquote": {blockquote, 340},
		"figure":     {figure, 240},
		"figcaption": {figure, 240},
		"form":       {formElement, 316},
		"address":    {address, 296},
		"hgroup":     {hgroup, 260},
		"search":     {search, 290},
		"center":     {center, 280},
		"fieldset":   {fieldset, 240},
		"legend":     {fieldset, 240},
	}
}

// div is a hero's stats: a box holding a box per line, stacked.
func div(*ui.Document) *ui.Node {
	return html.Div(css.Style("border: 1px dashed #999; padding: 8px"),
		html.Div(ui.Text("Health 80 / 100")),
		html.Div(ui.Text("Mana 35 / 50")),
		html.Div(ui.Text("Gold 120")),
	)
}

// section is a settings screen in two themed parts, each with its heading.
func section(*ui.Document) *ui.Node {
	return html.Div(
		html.Section(ui.ID("audio"), css.Style("border: 1px dashed #999; padding: 8px; margin-bottom: 8px"),
			html.H3(ui.Text("Audio")),
			html.P(ui.Text("Music 80%, effects 60%")),
		),
		html.Section(ui.ID("video"), css.Style("border: 1px dashed #999; padding: 8px"),
			html.H3(ui.Text("Video")),
			html.P(ui.Text("1920 × 1080, fullscreen")),
		),
	)
}

// header is the top of an inventory screen: its title and what it holds.
func header(*ui.Document) *ui.Node {
	return html.Div(
		html.Header(css.Style("border-bottom: 1px dashed #999; padding-bottom: 8px; margin-bottom: 8px"),
			html.H2(ui.Text("Inventory")),
			html.P(ui.Text("12 of 20 slots used")),
		),
		html.P(ui.Text("Iron sword, 3 potions, a map")),
	)
}

// footer is the bottom of an inventory screen: the keys it takes.
func footer(*ui.Document) *ui.Node {
	return html.Div(
		html.H2(ui.Text("Inventory")),
		html.P(ui.Text("Iron sword, 3 potions, a map")),
		html.Footer(css.Style("border-top: 1px dashed #999; padding-top: 8px; margin-top: 8px"),
			ui.Text("Enter to use, Esc to close"),
		),
	)
}

// nav is a pause menu's way to the game's other screens.
func nav(*ui.Document) *ui.Node {
	return html.Nav(ui.ID("menu"), css.Style("border: 1px dashed #999; padding: 8px"),
		html.Button(ui.Text("Resume")),
		ui.Text(" "),
		html.Button(ui.Text("Map")),
		ui.Text(" "),
		html.Button(ui.Text("Settings")),
		ui.Text(" "),
		html.Button(ui.Text("Quit")),
	)
}

// mainElement is a quest log's own content, between its title and its keys.
func mainElement(*ui.Document) *ui.Node {
	return html.Div(
		html.H2(ui.Text("Quest log")),
		html.Main(css.Style("border: 1px dashed #999; padding: 8px; margin: 8px 0"),
			html.P(ui.Text("Find the lost key")),
			html.P(ui.Text("Light the three beacons")),
			html.P(ui.Text("Talk to the smith")),
		),
		html.Footer(ui.Text("Esc to close")),
	)
}

// aside is a tip beside a shop's goods, apart from them.
func aside(*ui.Document) *ui.Node {
	return html.Div(css.Style("display: flex; gap: 12px"),
		html.Div(
			html.H3(ui.Text("Shop")),
			html.P(ui.Text("Potion, 10 gold")),
			html.P(ui.Text("Rope, 4 gold")),
			html.P(ui.Text("Lantern, 25 gold")),
		),
		html.Aside(css.Style("width: 160px; border: 1px dashed #999; padding: 8px; background-color: #f2f2f2"),
			html.P(ui.Text("Tip: lanterns light the crypt for ten minutes.")),
		),
	)
}

// article is a quest log's entries, each one whole on its own.
func article(*ui.Document) *ui.Node {
	return html.Div(
		html.Article(ui.ID("key"), css.Style("border: 1px dashed #999; padding: 8px; margin-bottom: 8px"),
			html.H3(ui.Text("The lost key")),
			html.P(ui.Text("The smith dropped it in the well.")),
		),
		html.Article(ui.ID("beacons"), css.Style("border: 1px dashed #999; padding: 8px"),
			html.H3(ui.Text("The three beacons")),
			html.P(ui.Text("Two are lit; one is left.")),
		),
	)
}

// blockquote is what the innkeeper said, set in from the line before it.
func blockquote(*ui.Document) *ui.Node {
	return html.Div(
		html.P(ui.Text("The innkeeper lowers her voice:")),
		html.Blockquote(ui.Text("Nobody who went down to the crypt after dark came back the same.")),
	)
}

// figure is the panel picture with its caption under it.
func figure(*ui.Document) *ui.Node {
	return html.Figure(
		html.Img(
			ui.Attr("src", "panel.png"),
			ui.Attr("alt", "A panel"),
			css.Style("width: 72px; image-rendering: pixelated"),
		),
		html.Figcaption(ui.Text("The crypt's seal")),
	)
}

// formElement is a new hero's name and the button that makes it.
func formElement(*ui.Document) *ui.Node {
	return html.Form(ui.ID("new-hero"),
		html.Label(ui.For("hero"), ui.Text("Hero")),
		ui.Text(" "),
		html.Input(ui.ID("hero"), ui.Value("Aldric")),
		ui.Text(" "),
		html.Button(ui.Text("Create")),
	)
}

// address is who made the game, one line each.
func address(*ui.Document) *ui.Node {
	return html.Address(
		ui.Text("Lantervale studio"),
		html.Br(),
		ui.Text("Made by two leads and their agents"),
	)
}

// hgroup is a screen's title with the line that goes with it.
func hgroup(*ui.Document) *ui.Node {
	return html.Hgroup(css.Style("border: 1px dashed #999; padding: 0 8px"),
		html.H2(ui.Text("The Crypt")),
		html.P(ui.Text("Floor 3, the flooded halls")),
	)
}

// search is the field and button that look through the bestiary.
func search(*ui.Document) *ui.Node {
	return html.Search(css.Style("border: 1px dashed #999; padding: 8px"),
		html.Input(ui.Type("search"), ui.Placeholder("Search the bestiary")),
		ui.Text(" "),
		html.Button(ui.Text("Find")),
	)
}

// center is a game over screen's two lines, centred.
func center(*ui.Document) *ui.Node {
	return html.Center(css.Style("border: 1px dashed #999; padding: 8px"),
		html.Div(ui.Text("Game over")),
		html.Div(ui.Text("Press Enter to try again")),
	)
}

// fieldset is the sound settings in a frame, its legend on the frame's top line.
func fieldset(*ui.Document) *ui.Node {
	return html.Fieldset(
		html.Legend(ui.Text("Sound")),
		html.Div(html.Label(html.Input(ui.Type("checkbox"), ui.Checked(true)), ui.Text(" Music"))),
		html.Div(html.Label(html.Input(ui.Type("checkbox")), ui.Text(" Effects"))),
	)
}
