// A first screen: a window with a Document in it, built from the kit and
// styled in Go. A panel in the middle of the window holds a title, a field
// for a name and a button; the greeting under them says hello to the name.
//
//	go run ./examples/61-first-screen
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

func main() {
	win := platform.NewWindow(
		platform.Title("ember · a first screen"),
		platform.Size(480, 300),
		platform.FixedSize(),
	)
	screen := newScreen()
	win.Add(screen.doc)

	ember.New().
		AddEntities(win).
		MustRun()
}

// page centres the body's content and gives the greeting its look.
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

	greeting := style.Rule(
		selector.Class("greeting"),
		style.Color(style.Hex("#8cc7f2")),
		style.FontSize(style.Px(20)),
	)

	return style.Sheet(
		"page",
		whole,
		centred,
		greeting,
	)
}

// screen is the Document and the two nodes its callbacks read and write.
type screen struct {
	doc      *ui.Document
	name     *ui.Node
	greeting *ui.Node
}

func newScreen() *screen {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)

	s := &screen{doc: doc}
	s.name = kit.TextInput(
		"",
		ui.Placeholder("Your name"),
		ui.Attr("autofocus", ""),
		ui.OnSubmit(s.greet),
	)
	s.greeting = kit.Label("Who are you?", ui.Class("greeting"))

	button := kit.Button("Say hello", ui.ID("hello"), ui.OnClick(s.greet))
	form := kit.Row(kit.Gap(8), s.name, button)
	column := kit.Column(kit.Gap(16), kit.Label("Welcome to ember"), form, s.greeting)
	doc.Body().Append(kit.Panel(kit.Padding(24), column))

	return s
}

func (s *screen) greet(ui.Event) {
	name := s.doc.Value(s.name)
	if name == "" {
		s.greeting.SetText("Who are you?")
		return
	}

	s.greeting.SetText("Hello, " + name + "!")
}
