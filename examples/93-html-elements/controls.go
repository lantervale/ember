package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func controls() map[string]element {
	return map[string]element{
		"button":   {button, 240},
		"input":    {input, 296},
		"select":   {selectElement, 288},
		"option":   {option, 200},
		"optgroup": {optgroup, 220},
		"textarea": {textarea, 300},
		"progress": {progress, 296},
		"meter":    {meter, 272},
	}
}

// button is a pair of a game's dialog buttons, the second disabled.
func button(*ui.Document) *ui.Node {
	return html.Div(
		html.Button(ui.ID("save"), ui.Text("Save")),
		ui.Text(" "),
		html.Button(ui.Text("Delete"), ui.Disabled()),
	)
}

// form lays labels and controls out in two columns, the controls one
// width; a label sits on its control's text, or centred beside a control
// with none.
func form(cells ...ui.Arg) *ui.Node {
	return html.Div(
		append(
			[]ui.Arg{
				css.Style(
					"display: grid; width: max-content; grid-template-columns: max-content 180px; " +
						"gap: 6px 10px; align-items: baseline",
				),
			},
			cells...)...)
}

const (
	field   = "width: 100%"
	beside  = "align-self: center"
	ownSize = "align-self: center; justify-self: start"
)

// input is a settings form with one input of each type.
func input(*ui.Document) *ui.Node {
	return form(
		html.Label(ui.For("name"), ui.Text("Name")),
		html.Input(ui.ID("name"), css.Style(field), ui.Value("Ayla")),
		html.Label(ui.For("gold"), ui.Text("Gold")),
		html.Input(ui.ID("gold"), css.Style(field), ui.Type("number"), ui.Value("250"), ui.Attr("min", "0")),
		html.Label(ui.For("volume"), ui.Text("Volume"), css.Style(beside)),
		html.Input(ui.ID("volume"), css.Style(ownSize+"; width: 100%"), ui.Type("range"), ui.Value("70")),
		html.Label(ui.For("subtitles"), ui.Text("Subtitles"), css.Style(beside)),
		html.Input(ui.ID("subtitles"), css.Style(ownSize), ui.Type("checkbox"), ui.Checked(true)),
		html.Label(ui.For("music"), ui.Text("Music"), css.Style(beside)),
		html.Input(ui.ID("music"), css.Style(ownSize), ui.Type("checkbox"), ui.Attr("switch", ""), ui.Checked(true)),
		html.Label(ui.Text("Camera"), css.Style(beside)),
		html.Div(
			css.Style(beside),
			html.Label(
				html.Input(ui.Type("radio"), ui.Attr("name", "camera"), ui.Value("follow"), ui.Checked(true)),
				ui.Text(" Follow "),
			),
			html.Label(html.Input(ui.Type("radio"), ui.Attr("name", "camera"), ui.Value("free")), ui.Text(" Free")),
		),
		html.Label(ui.For("search"), ui.Text("Search")),
		html.Input(ui.ID("search"), css.Style(field), ui.Type("search"), ui.Placeholder("Item name")),
		html.Label(ui.For("password"), ui.Text("Password")),
		html.Input(ui.ID("password"), css.Style(field), ui.Type("password"), ui.Value("dragon")),
	)
}

// selectElement is a game's difficulty, chosen, and its class, not yet.
func selectElement(*ui.Document) *ui.Node {
	return form(
		html.Label(ui.For("difficulty"), ui.Text("Difficulty")),
		html.Select(ui.ID("difficulty"), css.Style(field),
			html.Option(ui.Text("Easy")),
			html.Option(ui.Text("Normal"), ui.Selected()),
			html.Option(ui.Text("Hard")),
		),
		html.Label(ui.For("class"), ui.Text("Class")),
		html.Select(ui.ID("class"), css.Style(field), ui.Placeholder("Pick one"),
			html.Option(ui.Value("warrior"), ui.Text("Warrior")),
			html.Option(ui.Value("mage"), ui.Text("Mage")),
			html.Option(ui.Value("rogue"), ui.Text("Rogue")),
		),
	)
}

// option is a select's options: one chosen, one not yet unlocked.
func option(*ui.Document) *ui.Node {
	return html.Label(ui.Text("Difficulty "), html.Select(
		html.Option(ui.Value("easy"), ui.Text("Easy")),
		html.Option(ui.Value("normal"), ui.Text("Normal"), ui.Selected()),
		html.Option(ui.Value("nightmare"), ui.Text("Nightmare"), ui.Disabled()),
	))
}

// optgroup is a hero's weapon, chosen among groups, one of them locked,
// with room below for its open list.
func optgroup(*ui.Document) *ui.Node {
	return html.Label(css.Style("display: block; height: 220px"), ui.Text("Weapon "), html.Select(
		html.Option(ui.Text("Fists")),
		html.Optgroup("Blades", html.Option(ui.Text("Sword")), html.Option(ui.Text("Dagger"), ui.Selected())),
		html.Optgroup("Magic", html.Option(ui.Text("Wand")), html.Option(ui.Text("Staff"))),
		html.Optgroup("Cursed", ui.Disabled(), html.Option(ui.Text("Bone flail"))),
	))
}

// textarea is a quest log's notes, four rows of thirty characters.
func textarea(*ui.Document) *ui.Node {
	return html.Textarea(ui.Attr("rows", "4"), ui.Attr("cols", "30"),
		ui.Text("Find the old well north of the village. The miller said the key is under the bridge."))
}

// progress is a download at 70% and a wait of unknown length.
func progress(*ui.Document) *ui.Node {
	return form(
		html.Label(ui.For("download"), ui.Text("Download"), css.Style(beside)),
		html.Progress(ui.ID("download"), css.Style(ownSize), ui.Value("70"), ui.Attr("max", "100")),
		html.Label(ui.For("waiting"), ui.Text("Waiting"), css.Style(beside)),
		html.Progress(ui.ID("waiting"), css.Style(ownSize)),
	)
}

// meter is a hero's needs, each in the colour of its region.
func meter(*ui.Document) *ui.Node {
	var cells []ui.Arg
	needs := []struct{ id, name, value string }{
		{"health", "Health", "0.9"}, {"food", "Food", "0.5"}, {"water", "Water", "0.2"},
	}
	for _, need := range needs {
		cells = append(
			cells,
			html.Label(ui.For(need.id), ui.Text(need.name), css.Style(beside)),
			html.Meter(
				ui.ID(need.id),
				css.Style(ownSize),
				ui.Value(need.value),
				ui.Attr("low", "0.3"),
				ui.Attr("high", "0.7"),
				ui.Attr("optimum", "1"),
			),
		)
	}
	return form(cells...)
}
