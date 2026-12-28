// 34 Tooltips on the kit's other parts, each tip pinned open: on a menu item, a sidebar item, a
// thumbnail, a row and a choice, which keep their layout, then tips whose label wraps, is
// centred or in capitals.
package main

import (
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
body { background-color: var(--window-color); padding: 16px; display: grid; grid-template-columns: max-content 150px;
  gap: 18px 16px; align-items: baseline; }
.narrow { width: 130px; }
.whole { grid-column: 1 / -1; justify-self: start; }
.tall-tip { margin-bottom: 30px; }
`

func main() {
	d := usual.Document(kit.Theme(), css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	row := func(name string, n *ui.Node) {
		d.Body().Append(kit.Label(name, ui.Class("kit-form-label")), html.Div(n))
		pages.Pin(d, n, dom.Hover)
	}
	tip := func(args ...ui.Arg) ui.Arg { return kit.Tooltip(kit.Label("What it is for", args...)) }

	row("menu item", kit.MenuItem("Open", kit.Shortcut("Meta+O"), tip()))
	row("sidebar item", kit.SidebarItem("Maps", tip()))

	thumbnail := kit.Thumbnail("a thumbnail", "", tip())
	d.Body().Append(html.Div(ui.Class("whole"), thumbnail))
	pages.Pin(d, thumbnail, dom.Hover)

	row("row", kit.Row(kit.Button("Undo"), kit.Button("Redo"), tip()))
	row("choice", kit.Choice(0, []*ui.Node{kit.Label("Day"), kit.Label("Night")}, tip()))
	row("wraps", kit.Label("Save", ui.Class("tall-tip"),
		kit.Tooltip(kit.Label("Saves the tileset and its pictures", kit.Wrap(), ui.Class("narrow")))))
	row("centred", kit.Label("Grid", kit.Tooltip(kit.Label("Shows it", kit.Center(), ui.Class("narrow")))))
	row("capitals", kit.Label("Zoom", tip(kit.Caps())))
	pages.Run(d, 440, 470)
}
