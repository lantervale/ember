package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func lists() map[string]element {
	return map[string]element{
		"ul":   {ul, 240},
		"li":   {ul, 240},
		"ol":   {ol, 228},
		"menu": {menu, 160},
		"dl":   {dl, 308},
		"dt":   {dl, 308},
		"dd":   {dl, 308},
	}
}

// ul is a pack's contents, the potions listed a level down, their flasks
// one more.
func ul(*ui.Document) *ui.Node {
	return html.Ul(
		html.Li(ui.Text("Iron sword")),
		html.Li(ui.Text("Potions"),
			html.Ul(
				html.Li(ui.Text("Healing"),
					html.Ul(html.Li(ui.Text("Two flasks"))),
				),
				html.Li(ui.Text("Mana")),
			),
		),
		html.Li(ui.Text("A map of the crypt")),
	)
}

// ol is a quest's steps in order, and its last two numbered from 4.
func ol(*ui.Document) *ui.Node {
	return html.Div(
		html.Ol(
			html.Li(ui.Text("Find the lost key")),
			html.Li(ui.Text("Open the cellar door")),
			html.Li(ui.Text("Light the beacon")),
		),
		html.Ol(ui.Attr("start", "4"),
			html.Li(ui.Text("Return to the smith")),
			html.Li(ui.Text("Claim the reward")),
		),
	)
}

// menu is what a held item can do, a button per item.
func menu(*ui.Document) *ui.Node {
	return html.Menu(
		html.Li(html.Button(ui.Text("Use"))),
		html.Li(html.Button(ui.Text("Drop"))),
		html.Li(html.Button(ui.Text("Inspect"))),
	)
}

// dl is a bestiary: each creature's name over what it is.
func dl(*ui.Document) *ui.Node {
	return html.Dl(
		html.Dt(ui.Text("Slime")),
		html.Dd(ui.Text("Slow, and splits in two when hit.")),
		html.Dt(ui.Text("Wraith")),
		html.Dd(ui.Text("Only seen in the dark.")),
	)
}
