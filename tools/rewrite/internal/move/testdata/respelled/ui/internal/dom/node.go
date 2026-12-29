// Package dom has the nodes.
package dom

type Tag int

func (t Tag) String() string { return "" }

type Node struct{ children []*Node }

func (n *Node) Tag() Tag { return 0 }

func (n *Node) TagName() string { return "" }

func (n *Node) SetID(id string) {}

func (n *Node) SetAttr(name, value string) {}

func (n *Node) Walk(fn func(*Node) bool) {}

func (n *Node) Children() []*Node { return n.children }
