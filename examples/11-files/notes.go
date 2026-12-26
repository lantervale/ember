package main

import (
	"os"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// page centres the notes panel and lets the note take its width.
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
		style.BoxSizing(style.BorderBox),
	)

	note := style.Rule(
		selector.ID("note"),
		style.Width(style.Percent(100)),
		style.BoxSizing(style.BorderBox),
	)

	return style.Sheet(
		"page",
		whole,
		centred,
		panel,
		note,
	)
}

// notes is the app: a note, Open… and Save… buttons that ask the system's
// dialogs over its window, and a line that says what happened last.
type notes struct {
	window *platform.Window
	doc    *ui.Document
	note   *ui.Node
	status *ui.Node
	// lastAsked is the dialog asked last.
	lastAsked *platform.FileDialog
}

func newNotes(win *platform.Window) *notes {
	n := &notes{window: win}
	n.doc = ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	n.note = kit.TextArea(
		"",
		ui.ID("note"),
		ui.Placeholder("Open a text file, or write one and save it."),
		kit.Rows(14),
	)
	n.status = kit.Label(
		"Nothing opened yet.",
		ui.ID("status"),
		kit.Expand(),
	)
	open := kit.Button(
		"Open…",
		ui.ID("open"),
		ui.OnClick(func(ui.Event) { n.askOpen() }),
	)
	save := kit.Button(
		"Save…",
		ui.ID("save"),
		ui.OnClick(func(ui.Event) { n.askSave() }),
	)

	buttons := kit.Row(
		kit.Gap(10),
		n.status,
		open,
		save,
	)
	column := kit.Column(
		kit.Gap(10),
		kit.Fill(),
		n.note,
		buttons,
	)
	panel := kit.Panel(
		ui.ID("notes"),
		kit.Padding(16),
		column,
	)
	n.doc.Body().Append(panel)
	win.Add(n.doc)
	return n
}

// askOpen shows the system's Open dialog for one text file.
func (n *notes) askOpen() {
	dialog := platform.NewOpenDialog(
		platform.FileTypes("txt", "md"),
	)
	n.lastAsked = dialog
	n.window.Ask(dialog)
}

// askSave shows the system's Save dialog, offering notes.txt.
func (n *notes) askSave() {
	dialog := platform.NewSaveDialog(
		platform.FileTypes("txt"),
		platform.SuggestedName("notes.txt"),
	)
	n.lastAsked = dialog
	n.window.Ask(dialog)
}

// load puts the file at path in the note.
func (n *notes) load(path string) {
	text, err := os.ReadFile(path)
	if err != nil {
		n.status.SetText("Could not open " + path + ".")
		return
	}
	n.doc.SetValue(n.note, string(text))
	n.status.SetText("Opened " + path + ".")
}

// store writes the note to path.
func (n *notes) store(path string) {
	text := n.doc.Value(n.note)
	err := os.WriteFile(path, []byte(text), 0o600)
	if err != nil {
		n.status.SetText("Could not save " + path + ".")
		return
	}
	n.status.SetText("Saved " + path + ".")
}

// files answers the dialogs the user has answered, the files the system
// hands the program, a double click in the Finder or a drop on its Dock
// icon, and the links it hands it.
type files struct {
	notes   *notes
	answers world.Reader[platform.DialogAnswered]
	opened  world.Reader[platform.FilesOpened]
	links   world.Reader[platform.LinkOpened]
}

func (s *files) Update(f world.Frame) {
	for a := range s.answers.Read(f.World) {
		s.answered(a)
	}
	for o := range s.opened.Read(f.World) {
		s.notes.load(o.Paths[0])
	}
	for l := range s.links.Read(f.World) {
		s.notes.status.SetText("Asked to open " + l.URL + ".")
	}
}

// answered opens or saves the path the user chose, and does nothing when
// they cancelled.
func (s *files) answered(a platform.DialogAnswered) {
	if len(a.Paths) == 0 {
		s.notes.status.SetText("Cancelled.")
		return
	}
	if a.Dialog.Saving() {
		s.notes.store(a.Paths[0])
		return
	}
	s.notes.load(a.Paths[0])
}
