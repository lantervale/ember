// Layout: a game's main menu that fills its window at any size. A Column
// padded inside the window stacks a title, a grid of levels and a footer;
// two spacers that Expand share the height left over, so the grid stays in
// the middle, and the footer Fills the width, its label Expanding to push
// the buttons apart. Resize the window to watch it follow.
//
//	go run ./examples/16-layout
package main

import (
	"fmt"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// page lets the menu take the window's whole height.
func page() style.Stylesheet {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))

	menu := style.Rule(
		selector.Class("menu"),
		style.Height(style.Percent(100)),
		style.BoxSizing(style.BorderBox),
	)

	title := style.Rule(
		selector.ID("title"),
		style.FontSize(style.Px(32)),
	)

	return style.Sheet(
		"page",
		whole,
		menu,
		title,
	)
}

func main() {
	win := platform.NewWindow(
		platform.Title("ember · layout"),
		platform.Size(640, 400),
		platform.MinSize(420, 320),
	)
	win.Add(newMenu())

	ember.New().
		AddEntities(win).
		MustRun()
}

// newMenu is the whole screen: a padded column of the title, the levels
// between two spacers, and the footer.
func newMenu() *ui.Document {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	level := ui.Styled(
		style.Width(style.Px(72)),
		style.Height(style.Px(56)),
	)
	levels := kit.Grid(4, kit.Gap(12), ui.ID("levels"))
	for n := 1; n <= 8; n++ {
		levels.Append(kit.Button(fmt.Sprint(n), level))
	}

	button := ui.Styled(
		style.Width(style.Px(110)),
		style.Height(style.Px(36)),
	)
	footer := kit.Row(kit.Fill(), kit.Gap(12), kit.AlignCenter(), ui.ID("footer"),
		kit.Button("Settings", button),
		kit.Label("ember 0.1", kit.Expand(), kit.Center()),
		kit.Button("Quit", button),
	)

	doc.Body().Append(kit.Column(ui.Class("menu"), kit.Padding(24), kit.Gap(16), kit.AlignCenter(),
		kit.Label("Ember Quest", ui.ID("title")),
		html.Div(kit.Expand()),
		levels,
		html.Div(kit.Expand()),
		footer,
	))
	return doc
}
