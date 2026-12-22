package cases

import (
	"html"

	"github.com/lantervale/ember/ui"
)

func taken() *ui.Node {
	return ui.Div(ui.Text(html.EscapeString("<b>")))
}
