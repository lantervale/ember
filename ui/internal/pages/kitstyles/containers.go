package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// containers are what a program puts a part in, each round the part it is given.
func containers() map[string]func(n *ui.Node) *ui.Node {
	return map[string]func(n *ui.Node) *ui.Node{
		alone:            func(n *ui.Node) *ui.Node { return html.Div(n) },
		"Row":            func(n *ui.Node) *ui.Node { return kit.Row(n) },
		"Column":         func(n *ui.Node) *ui.Node { return kit.Column(n) },
		"Toolbar":        func(n *ui.Node) *ui.Node { return kit.Toolbar(n) },
		"Panel":          func(n *ui.Node) *ui.Node { return kit.Panel(n) },
		"Scroll":         func(n *ui.Node) *ui.Node { return kit.Scroll(n) },
		"Window":         func(n *ui.Node) *ui.Node { return kit.Window("title", n) },
		"compact Window": func(n *ui.Node) *ui.Node { return kit.Window("title", n, kit.Compact()) },
		"Tooltip":        func(n *ui.Node) *ui.Node { return kit.Label("held", kit.Tooltip(n)) },
		"Field":          func(n *ui.Node) *ui.Node { return kit.Form(kit.Field("label", n)) },
		"fixed Field": func(n *ui.Node) *ui.Node {
			form := kit.Form(kit.Field("label", n))
			kit.SetFieldWidth(form, 120)

			return form
		},
		"Choice": func(n *ui.Node) *ui.Node { return kit.Choice(0, []*ui.Node{n}, kit.Segmented()) },
		"Menu": func(n *ui.Node) *ui.Node {
			menu := kit.Menu(n)
			menu.SetAttr("open", "")

			return menu
		},
		"TableCell": func(n *ui.Node) *ui.Node {
			row := kit.TableRow("")
			row.Children()[0].Append(n)

			return kit.Table([]*ui.Node{kit.TableColumn("title")}, []*ui.Node{row})
		},
	}
}
