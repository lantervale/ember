package dom_test

import (
	"fmt"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// An app builds a list with package html, changes it with the methods of its nodes, and goes
// through it.
func Example() {
	players := html.Ul(ui.ID("players"),
		html.Li(ui.Text("Ada")),
		html.Li(ui.Text("Grace")),
	)

	first := players.Children()[0]
	first.SetText("Ada Lovelace")
	first.AddClass("leader")
	players.InsertBefore(html.Li(ui.Text("Mary")), first)
	players.Append(html.Li(ui.Text("Joan")))

	for n := range players.Descendants() {
		if n.IsText() {
			fmt.Println(n.Text())
		}
	}

	// Output:
	// Mary
	// Ada Lovelace
	// Grace
	// Joan
}
