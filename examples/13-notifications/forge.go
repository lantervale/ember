package main

import (
	"fmt"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// page puts what the body holds in the middle of the window.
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

	return style.Sheet("page", whole, centred)
}

// Forge notifies when the user asks, and shows what the system answers
// and which notification was clicked.
type Forge struct {
	notes      *platform.Notifier
	permission *ui.Node
	clicked    *ui.Node
	sent       int

	answers world.Reader[platform.NotifyPermissionChanged]
	clicks  world.Reader[platform.NotificationClicked]
}

// forgePage is the Document: a button that notifies, and two labels.
func forgePage(notes *platform.Notifier) (*ui.Document, *Forge) {
	forge := &Forge{
		notes:      notes,
		permission: kit.Label("Permission: unknown"),
		clicked:    kit.Label("Nothing clicked yet"),
	}
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	notify := kit.Button(
		"Notify me",
		ui.ID("notify"),
		ui.OnClick(forge.Notify),
	)
	column := kit.Column(
		kit.Gap(12),
		notify,
		forge.permission,
		forge.clicked,
	)
	doc.Body().Append(kit.Panel(kit.Padding(20), column))

	return doc, forge
}

// Notify shows a notification, its ID new each time so none replaces the
// one before.
func (f *Forge) Notify() {
	f.sent++
	note := platform.Notification{
		ID:    fmt.Sprintf("sword-%d", f.sent),
		Title: "The forge",
		Text:  fmt.Sprintf("Sword %d is ready.", f.sent),
	}
	f.notes.Notify(note)
}

// Update shows the system's answer and the last click.
func (f *Forge) Update(frame world.Frame) {
	for a := range f.answers.Read(frame.World) {
		f.permission.SetText("Permission: " + a.Permission.String())
	}

	for c := range f.clicks.Read(frame.World) {
		f.clicked.SetText("Clicked: " + c.ID)
	}
}
