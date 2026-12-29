// Package ui builds interfaces from Go: elements that a program names itself
// (Element), with the style and the behaviour it gives them (decision 0299,
// docs/design/ui.md). HTML's elements, html.Div and the others, are ember/html's,
// and styles written as CSS text are ember/css's. A Document holds one tree
// per window; its nodes are laid out the way Chrome lays out the same page,
// which ui/export writes.
package ui

import (
	"strconv"

	"github.com/lantervale/ember/internal/dom"
)

// Node is an element or a text node of a Document's tree.
type Node = dom.Node

// Arg is what an element's constructor takes: an attribute, or a child,
// since a *Node is one.
type Arg interface{ Apply(*Node) }

type option func(*Node)

func (o option) Apply(n *Node) { o(n) }

// element is an element of tag, built inside ui, which imports no name of html.
func element(tag dom.Tag, args ...Arg) *Node {
	n := dom.NewElement(tag)
	for _, a := range args {
		a.Apply(n)
	}
	return n
}

// Element is an element called name, one of the program's own (card, x-card):
// inline by default, with no look of its own and no behaviour but the one it
// is given (Press, EditLine…). A type selector of its name matches it, whatever
// the case, and it is written back by that name (decision 0278).
//
// A script, which a program that reads web pages may put in, is counted by selectors
// and never drawn.
func Element(name string, args ...Arg) *Node {
	n := dom.NewNamedElement(name)
	for _, a := range args {
		a.Apply(n)
	}
	return n
}

// PictureOf is the address of the picture n shows: an img's src, or the
// candidate its srcset or its picture's sources gave it as Chrome's
// currentSrc, an svg element's markup as a data URL. ok is false for an
// element with none.
func PictureOf(n *Node) (string, bool) { return dom.Picture(n) }

// ID sets the id attribute, read back with Node.ID.
func ID(id string) Arg { return option(func(n *Node) { n.SetID(id) }) }

// Class adds classes, read back with Node.Classes.
func Class(names ...string) Arg {
	return option(func(n *Node) {
		for _, c := range names {
			n.AddClass(c)
		}
	})
}

// Text adds a text node, read back with Node.Text.
func Text(s string) Arg { return option(func(n *Node) { n.Append(dom.NewText(s)) }) }

// Attr sets any attribute, read back with Node.Attr. The style attribute is CSS text:
// css.Style adds to it, and only a program that imports ember/css has it read.
func Attr(name, value string) Arg { return option(func(n *Node) { n.SetAttr(name, value) }) }

// ExactNames says the case of the element's attributes' names counts, as it
// does on an element that is not HTML (MathML; an svg says it by itself) and
// on every element of an XML document: attr() in a style then looks for the
// name as written, where on an HTML element it looks for the lowercase one.
// Read back with Node.ExactNames, changed with Node.SetExactNames.
func ExactNames() Arg { return option(func(n *Node) { n.SetExactNames(true) }) }

// Type sets an input's type, read back with Node.Attr("type").
func Type(t string) Arg { return Attr("type", t) }

// Value sets a control's value, read back with Node.Attr("value").
func Value(v string) Arg { return Attr("value", v) }

// For names the element a label is for, read back with Node.Attr("for").
func For(id string) Arg { return Attr("for", id) }

// Placeholder is a text field's or select's text while empty, read back
// with Node.Attr("placeholder").
func Placeholder(text string) Arg { return Attr("placeholder", text) }

func flag(name string, on bool) Arg {
	return option(func(n *Node) {
		if on {
			n.SetAttr(name, "")
		} else {
			n.RemoveAttr(name)
		}
	})
}

// Checked starts a checkbox checked, read back with Document.Checked.
func Checked(on bool) Arg { return flag("checked", on) }

// Open starts a details open, read back with Node.Attr("open").
func Open() Arg { return flag("open", true) }

// Disabled disables a control, read back with Node.Attr("disabled").
func Disabled() Arg { return flag("disabled", true) }

// Draggable lets the element be dragged onto a drop target, as the DOM's
// draggable="true" (decision 0062).
func Draggable() Arg { return Attr("draggable", attrTrue) }

// Selected starts an option chosen, read back with Document.Selected.
func Selected() Arg { return flag("selected", true) }

// TabIndex makes any element focusable in tab order i (-1 for click
// only), read back with Node.Attr("tabindex"). It gives the focus alone:
// an element presses as a button does, by the pointer, Enter, Space, a pad
// or automation, when it also has an OnClick.
func TabIndex(i int) Arg { return Attr("tabindex", strconv.Itoa(i)) }
