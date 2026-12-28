// Package dom is the tree of a page: its nodes, with what an app does to them as their
// methods, and what only a reader of web pages needs as functions, each of which begins with
// "For reading web pages:" (decision 0322).
package dom

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// Node is an element or a text of a page: ui.Node, under the tree's own name.
type Node = dom.Node

// NewElement is a new element of that name, as HTML writes it, in small letters: "div". One
// HTML does not have is an element of its own, as in a browser.
func NewElement(name string) *Node {
	name = strings.ToLower(name)
	if tag, known := dom.TagNamed(name); known {
		return dom.NewElement(tag)
	}

	return dom.NewNamedElement(name)
}

// NewText is a new text.
func NewText(text string) *Node { return dom.NewText(text) }

// For reading web pages: RefOf is what the program keeps on n (SetRef), nil for nothing.
func RefOf(n *Node) any { return dom.RefOf(n) }

// For reading web pages: SetRef keeps a value of the program's own on n, any it likes. It goes
// where n goes, and changes nothing of the page.
func SetRef(n *Node, ref any) { dom.SetRef(n, ref) }

// For reading web pages: FirstChild is the first node n holds, comments among them, nil for
// none.
func FirstChild(n *Node) *Node { return dom.FirstNode(n) }

// For reading web pages: LastChild is the last node n holds, comments among them, nil for
// none.
func LastChild(n *Node) *Node { return dom.LastNode(n) }

// For reading web pages: NextSibling is the node after n in its parent, comments among them,
// nil for none.
func NextSibling(n *Node) *Node { return dom.NextNode(n) }

// For reading web pages: PreviousSibling is the node before n in its parent, comments among
// them, nil for none.
func PreviousSibling(n *Node) *Node { return dom.PreviousNode(n) }
