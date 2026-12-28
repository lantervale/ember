// Package uses asks nodes what they are.
package uses

import (
	"fmt"

	"github.com/lantervale/ember/ui"
)

type crate struct{}

func (crate) Tag() fmt.Stringer { return nil }

func names(n *ui.Node) string {
	first := n.Children()[0].TagName() // of the first
	fmt.Println(n.TagName(), crate{}.Tag().String())

	return first + (n.TagName()) + n.TagName()
}

func number(n *ui.Node, id string) {
	n.SetAttr("id", id)
	n.SetAttr("id",
		n.Children()[0].TagName(),
	)
}

func walk(n *ui.Node) {
	n.Walk(func(*ui.Node) bool { return true })
}

func again(n *ui.Node) string { return n.TagName() }

func asAValue(n *ui.Node) func(string) { return n.SetID }
