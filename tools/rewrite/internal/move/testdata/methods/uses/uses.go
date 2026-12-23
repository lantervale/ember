// Package uses calls the methods in each way a file can.
package uses

import "github.com/lantervale/ember/ui"

type screen struct {
	*ui.Document
	value ui.Document
}

type page struct{ screen }

type other struct{}

func (other) SetStyle(string) {}

func calls(n *ui.Node, p page, s screen) string {
	n.SetStyle("width: 1px") // narrow
	ui.Div().SetStyle("")
	p.AddSheet("a", "b")
	s.value.AddSheet("a")
	p.Root().SetStyle(p.AddSheet("a").Text())
	other{}.SetStyle("mine")
	n.SetStyle(
		"height: 1px",
	)

	return s.
		AddSheet("a").
		Text()
}
