// Package dom has the element, which ui gives its name.
package dom

type Node struct{ css string }

func (n *Node) SetStyle(css string) { n.css = css }

func (n *Node) Style() string { return n.css }
