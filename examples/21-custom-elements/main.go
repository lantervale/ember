// Custom elements: Orb is drawn by the game on a canvas, and sits in a row
// next to the kit's labels and buttons. Health changes it when a button
// is clicked.
//
//	go run ./examples/21-custom-elements
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// page centres the panel and gives the orb and the buttons their size.
func page() style.Stylesheet {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))

	centred := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	orb := style.Rule(
		selector.ID("orb"),
		style.Width(style.Px(96)),
		style.Height(style.Px(96)),
	)

	buttons := style.Rule(
		selector.ID("hurt"),
		style.Width(style.Px(100)),
		style.Height(style.Px(32)),
	).Also(selector.ID("heal"))

	return style.Sheet(
		"page",
		whole,
		centred,
		orb,
		buttons,
	)
}

func main() {
	win := platform.NewWindow(
		platform.Title("ember · custom elements"),
		platform.Size(640, 360),
		platform.FixedSize(),
	)
	doc, _ := orbPage()
	win.Add(doc)
	ember.New().AddEntities(win).MustRun()
}

// orbPage is the Document: the orb beside the label and two buttons whose
// clicks call Health.
func orbPage() (*ui.Document, *Health) {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	health := &Health{orb: NewOrb(doc, 100, ui.ID("orb")), label: kit.Label("Health: 100", ui.ID("label"))}
	hurt := kit.Button("Hurt", ui.ID("hurt"), ui.OnClick(health.Hurt))
	heal := kit.Button("Heal", ui.ID("heal"), ui.OnClick(health.Heal))

	side := kit.Column(kit.Gap(12), health.label, kit.Row(kit.Gap(8), hurt, heal))
	doc.Body().Append(kit.Panel(kit.Padding(20), kit.Row(kit.Gap(20), health.orb.node, side)))
	return doc, health
}
