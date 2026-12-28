// Package dom is the tree of a page: its nodes, with what an app does to them as their
// methods, and what only a reader of web pages needs as functions, each of which begins with
// "For reading web pages:" (decision 0322).
package dom

import "github.com/lantervale/ember/internal/dom"

// Node is an element or a text of a page: ui.Node, under the tree's own name.
type Node = dom.Node

// For reading web pages: FirstChild is the first node n holds, nil for none.
func FirstChild(n *Node) *Node { return dom.FirstChild(n) }

// For reading web pages: LastChild is the last node n holds, nil for none.
func LastChild(n *Node) *Node { return dom.LastChild(n) }

// For reading web pages: NextSibling is the node after n in its parent, nil for none.
func NextSibling(n *Node) *Node { return dom.NextSibling(n) }

// For reading web pages: PreviousSibling is the node before n in its parent, nil for none.
func PreviousSibling(n *Node) *Node { return dom.PreviousSibling(n) }
