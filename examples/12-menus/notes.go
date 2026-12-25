package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
)

// page has the bar across the top, the note filling what is left and the
// status line under it.
const page = `html, body { height: 100%; }
body { display: flex; flex-direction: column; }
#content { flex: 1; padding: 16px; box-sizing: border-box; }
#note { width: 100%; box-sizing: border-box; }`

// notes is the app's state: the menus and what their items change.
type notes struct {
	menus  *menu.Menu
	save   *menu.Item
	wrap   *menu.Item
	doc    *ui.Document
	note   *ui.Node
	status *ui.Node
}

// newNotes builds the menus: an item's action changes the app, and the
// app greys out or checks items, the menus following.
func newNotes() *notes {
	n := &notes{}
	n.save = menu.NewItem("Save",
		menu.Shortcut(input.KeyS, menu.Primary),
		menu.Action(n.saved),
		menu.Disabled(),
	)
	n.wrap = menu.NewItem("Wrap",
		menu.Checked(),
		menu.Action(n.toggleWrap),
	)
	n.menus = menu.New("",
		menu.Submenu("File",
			menu.NewItem("New",
				menu.Shortcut(input.KeyN, menu.Primary),
				menu.Action(n.emptied),
			),
			menu.Separator(),
			n.save,
		),
		menu.Submenu("Edit",
			menu.NewItem("Find…",
				menu.Shortcut(input.KeyF, menu.Primary),
				menu.Action(func() { n.say("Find") }),
			),
		),
		menu.Submenu("View",
			n.wrap,
		),
	)

	return n
}

// document is the window's page: bar's node, the note and the status.
func (n *notes) document(bar *kit.ModelMenuBar) *ui.Document {
	n.doc = ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		css.CSS(page),
	)
	n.note = kit.TextArea(
		"Write here, then Save.",
		ui.ID("note"),
		kit.Rows(12),
		ui.Attr("autofocus", ""),
		ui.OnInput(n.edited),
	)
	n.status = kit.Label("", ui.ID("status"))
	content := kit.Column(
		ui.ID("content"),
		kit.Gap(10),
		n.note,
		n.status,
	)
	n.doc.Body().Append(
		bar.Node(),
		content,
	)

	return n.doc
}

func (n *notes) edited() {
	n.save.SetDisabled(false)
}

func (n *notes) saved() {
	n.save.SetDisabled(true)
	n.say("Saved")
}

func (n *notes) emptied() {
	n.doc.SetValue(n.note, "")
	n.save.SetDisabled(true)
	n.say("New note")
}

func (n *notes) toggleWrap() {
	wrap := !n.wrap.Checked()
	n.wrap.SetChecked(wrap)
	kit.SetNoWrap(n.note, !wrap)
}

func (n *notes) say(text string) {
	n.status.SetText(text)
}
