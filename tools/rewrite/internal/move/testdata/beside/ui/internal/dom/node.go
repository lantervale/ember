// Package dom has the nodes.
package dom

type Node struct{ children []*Node }

func (n *Node) Box() int { return 0 }

func (n *Node) Children() []*Node { return n.children }
