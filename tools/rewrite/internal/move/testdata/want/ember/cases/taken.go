package cases

import (
	"html"

	emberhtml "github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func taken() *ui.Node {
	return emberhtml.Div(ui.Text(html.EscapeString("<b>")))
}
