package main

import (
	"slices"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// inRow is the container of a Row.
const inRow = "Row"

// containers are what a program puts a part in, each round the part it is given.
func containers() map[string]func(n *ui.Node) *ui.Node {
	return map[string]func(n *ui.Node) *ui.Node{
		alone:            func(n *ui.Node) *ui.Node { return html.Div(n) },
		inRow:            func(n *ui.Node) *ui.Node { return kit.Row(n) },
		"Column":         func(n *ui.Node) *ui.Node { return kit.Column(n) },
		"Toolbar":        func(n *ui.Node) *ui.Node { return kit.Toolbar(n) },
		"Panel":          func(n *ui.Node) *ui.Node { return kit.Panel(n) },
		"Scroll":         func(n *ui.Node) *ui.Node { return kit.Scroll(n) },
		"Window":         func(n *ui.Node) *ui.Node { return kit.Window("title", n) },
		"compact Window": func(n *ui.Node) *ui.Node { return kit.Window("title", n, kit.Compact()) },
		"a tip":          func(n *ui.Node) *ui.Node { return kit.Label("held", kit.Tooltip(n)) },
		"Field":          func(n *ui.Node) *ui.Node { return kit.Form(kit.Field("label", n)) },
		"fixed Field": func(n *ui.Node) *ui.Node {
			form := kit.Form(kit.Field("label", n))
			kit.SetFieldWidth(form, 120)

			return form
		},
		"Choice":  func(n *ui.Node) *ui.Node { return kit.Choice(0, []*ui.Node{n}, kit.Segmented()) },
		"Menu":    func(n *ui.Node) *ui.Node { return opened(n) },
		"Card":    func(n *ui.Node) *ui.Node { return kit.Card(n) },
		"Sidebar": func(n *ui.Node) *ui.Node { return kit.Sidebar(kit.SidebarSection("title", n)) },
		"unified Window": func(n *ui.Node) *ui.Node {
			return kit.Window("title", kit.UnifiedToolbar(), kit.Toolbar(n))
		},
		"Alert": func(n *ui.Node) *ui.Node {
			alert := kit.Alert("title", "message", kit.Button("yes"))
			alert.Append(n)

			return alert
		},
		"TableCell": func(n *ui.Node) *ui.Node {
			row := kit.TableRow("")
			row.Children()[0].Append(n)

			return kit.Table([]*ui.Node{kit.TableColumn("title")}, []*ui.Node{row})
		},
	}
}

// forLooks reports a container the looks are tried in: they are many, and what a look does
// is mostly its part's.
func forLooks(container string) bool {
	return slices.Contains([]string{alone, inRow, "Field", "a tip"}, container)
}
