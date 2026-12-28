// Package uses takes nodes out in each way a file can.
package uses

import "github.com/lantervale/ember/ui"

type card struct {
	*ui.Node
	title ui.Node
}

type list struct{}

func (list) Remove(at int) {}

func made() *ui.Node { return &ui.Node{} }

func takes(page, item *ui.Node, held **ui.Node, c card) {
	page.Remove(item) // the item
	c.Remove(page.Children()[0])
	made().Remove(made())
	page.Remove(*held)
	page.Remove(&c.title)
	c.Node.Remove(
		item,
	)
	list{}.Remove(1)

	for _, child := range page.Children() {
		page.Remove(child)
	}
}

func asAValue(page *ui.Node) func(*ui.Node) { return page.Remove }
