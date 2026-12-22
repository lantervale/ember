package cases

import (
	look "github.com/lantervale/ember/css"
	view "github.com/lantervale/ember/ui"
)

func named() *view.Node {
	return view.Div(look.Narrow(), view.Style("height: 1px"))
}
