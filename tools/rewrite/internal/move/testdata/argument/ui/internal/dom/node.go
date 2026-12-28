// Package dom has the nodes.
package dom

type Node struct{ children []*Node }

func (n *Node) Remove(child *Node) {}

func (n *Node) Children() []*Node { return n.children }
