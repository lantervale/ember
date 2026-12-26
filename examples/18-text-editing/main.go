// Text editing: a notes app. A title input and a text area edit like any
// desktop's: select with Shift or the mouse, jump by word, undo, cut,
// copy and paste, double-click a word, scroll a long note. The word count
// follows as you type, and Wrap turns soft wrapping off for a horizontal
// scrollbar.
//
//	go run ./examples/18-text-editing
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

// page centres the 600 × 400 notes panel, sets the title's larger text,
// and lets the title and the note take the panel's width.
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

	panel := style.Rule(
		selector.ID("notes"),
		style.Width(style.Px(600)),
		style.Height(style.Px(400)),
		style.BoxSizing(style.BorderBox),
	)

	title := style.Rule(
		selector.ID("title"),
		style.FontSize(style.Px(20)),
	)

	fields := style.Rule(
		selector.ID("title"),
		style.Width(style.Percent(100)),
		style.BoxSizing(style.BorderBox),
	).Also(selector.ID("note"))

	return style.Sheet(
		"page",
		whole,
		centred,
		panel,
		title,
		fields,
	)
}

// note is what the app opens with.
//
//nolint:lll // its paragraphs are single lines the text area wraps
const note = `Ember notes

Select with Shift and the arrows, or drag with the mouse. Alt or Control with the arrows jumps a word, Home and End go to the line's ends.

Cut, copy and paste with Command or Control and X, C, V; undo with Z. Double-click a word, triple-click a line.

Scroll a long note with the wheel or the bar on the right; the caret stays in view as you type.`

func main() {
	win := platform.NewWindow(
		platform.Title("ember · text editing"),
		platform.Size(640, 440),
		platform.FixedSize(),
	)
	win.Add(notes())
	ember.New().AddEntities(win).MustRun()
}

// notes is the app: the title, the note, and under it the count and the
// Wrap check, which call back as the note changes and the check flips:
// unchecked, the note's lines stay whole, scrolling sideways.
func notes() *ui.Document {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	title := kit.TextInput("Ideas", ui.ID("title"), ui.Placeholder("Title"))
	count := kit.Label(countOf(note), ui.ID("count"), kit.Expand())
	body := kit.TextArea(
		note,
		ui.ID("note"),
		ui.Placeholder("Write something…"),
		kit.Rows(12),
		ui.Attr("autofocus", ""),
		ui.OnInput(func(e ui.Event) { count.SetText(countOf(doc.Value(e.Node))) }),
	)
	wrap := kit.Check("Wrap", ui.ID("wrap"), ui.Checked(true),
		ui.OnChange(func(e ui.Event) { kit.SetNoWrap(doc.ByID("note"), !doc.Checked(e.Node)) }))

	doc.Body().Append(kit.Panel(ui.ID("notes"), kit.Padding(16),
		kit.Column(kit.Gap(10), kit.Fill(), title, body, kit.Row(kit.Gap(16), count, wrap)),
	))
	return doc
}
