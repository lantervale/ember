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
	item.Remove() // the item
	page.Children()[0].Remove()
	made().Remove()
	(*held).Remove()
	(&c.title).Remove()
	item.Remove()
	list{}.Remove(1)

	for _, child := range page.Children() {
		child.Remove()
	}
}

func asAValue(page *ui.Node) func(*ui.Node) { return page.Remove }
