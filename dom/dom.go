// Package dom is the tree of a page: elements and texts.
//
// An app builds its tree with package html, and changes it with the methods of [Node]. Of this
// package's functions it may use two: [NewElement], for a tag html does not have, and
// [NewText]. Every other name here is for a program that reads web pages, as a browser does,
// and says so first: "For reading web pages:" (decision 0322).
package dom

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// Node is an element or a text of a page: ui.Node, under the tree's own name.
type Node = dom.Node

// NewElement is a new element of HTML of that name, in any case: "div". One HTML does not have
// is an element of its own, and a script or a title is never drawn, all as in a browser.
func NewElement(name string) *Node {
	const html = "http://www.w3.org/1999/xhtml"

	return dom.NewElementNS(html, strings.ToLower(name))
}

// NewText is a new text.
func NewText(text string) *Node { return dom.NewText(text) }

// For reading web pages: RefOf is what the program keeps on n (SetRef), nil for nothing.
func RefOf(n *Node) any { return dom.RefOf(n) }

// For reading web pages: SetRef keeps a value of the program's own on n, any it likes. It goes
// where n goes, and changes nothing of the page.
func SetRef(n *Node, ref any) { dom.SetRef(n, ref) }

// For reading web pages: SetFormOf ties a field to a form it is not inside; an app writes the
// form's id in the field's form attribute, and does not need this. HTML's parser makes such a tie
// in <table><form><tr><td><input>, where the form stands empty in the table, and a page is not to
// find an attribute for it. Package html makes none, as a form it builds is closed. A submit,
// Enter, what is valid and a group of radios then go by form.
//
// The tie ends as HTML has it: once the field or the form is taken out and the other is not taken
// out with it, once the field's form attribute is written or taken away, and for a form of nil.
func SetFormOf(field, form *Node) { dom.SetFormOf(field, form) }

// For reading web pages: FormOf is the form a field is of, the one ember goes by when a form is
// sent or reset, for what is valid and for a group of radios. A field gets it in one of three
// ways, the first that holds: SetFormOf tied it to one; its form attribute has the id of one; or
// it is inside one, the nearest. It is nil with none.
//
// As in a browser, a form attribute that names no form leaves the field without one, though it
// is inside another, and one of a field that is in no page is not read.
func FormOf(field *Node) *Node { return dom.FormOf(field) }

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

// For reading web pages: MoveBefore moves node, in the tree of parent, to just before a child of
// parent, or to the end for nil, as a page's moveBefore. What runs on it and on what it holds goes
// on, where a node taken out and put in again starts anew, as in a browser.
func MoveBefore(parent, node, before *Node) { dom.MoveBefore(parent, node, before) }
