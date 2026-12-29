// Package uses asks nodes what they are.
package uses

import (
	"fmt"

	"github.com/lantervale/ember/ui"
)

type crate struct{}

func (crate) Tag() fmt.Stringer { return nil }

func names(n *ui.Node) string {
	first := n.Children()[0].Tag().String() // of the first
	fmt.Println(n.Tag(), crate{}.Tag().String())

	return first + (n.Tag()).String() + n.Tag().
		String()
}

func number(n *ui.Node, id string) {
	n.SetID(id)
	n.SetID(
		n.Children()[0].Tag().String(),
	)
}

func walk(n *ui.Node) {
	n.Walk(func(*ui.Node) bool { return true })
}

func again(n *ui.Node) string { return n.TagName() }

func asAValue(n *ui.Node) func(string) { return n.SetID }
