package cases

import (
	look "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	view "github.com/lantervale/ember/ui"
)

func named() *view.Node {
	return html.Div(look.Narrow(), look.Style("height: 1px"))
}
