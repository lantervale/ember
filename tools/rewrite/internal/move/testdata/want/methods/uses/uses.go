// Package uses calls the methods in each way a file can.
package uses

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

type screen struct {
	*ui.Document
	value ui.Document
}

type page struct{ screen }

type other struct{}

func (other) SetStyle(string) {}

func calls(n *ui.Node, p page, s screen) string {
	css.SetStyle(n, "width: 1px") // narrow
	css.SetStyle(ui.Div(), "")
	css.AddSheet(p.screen.Document, "a", "b")
	css.AddSheet(&s.value, "a")
	css.SetStyle(p.Root(), css.Text(css.AddSheet(p.screen.Document, "a")))
	other{}.SetStyle("mine")
	css.SetStyle(
		n,
		"height: 1px",
	)

	return css.Text(css.AddSheet(s.Document, "a"))
}
