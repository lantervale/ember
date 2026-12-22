// Package cases holds one way of using ui a file.
package cases

import (
	"fmt"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// Card is a ui.Div: a comment and a string keep what they say.
func Card() *ui.Node {
	fmt.Println("ui.Div")

	return html.Div(
		css.Style("width: 10px"), // narrow
		ui.Text("a"),             // its text
		html.Span(ui.Text("b")),
	)
}
