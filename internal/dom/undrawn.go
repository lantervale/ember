package dom

import "slices"

// undrawnNames are the elements of HTML that are in a page and never drawn (Undrawn). A
// noscript is none: it shows where scripts are off, and the sheet of the program that runs
// them hides it.
//
//nolint:gochecknoglobals // a table
var undrawnNames = []string{"base", "head", "link", "meta", "script", "style", "template", "title"}

// UndrawnNames are the names of the elements that are never drawn, in their order.
func UndrawnNames() []string { return slices.Clone(undrawnNames) }

// Undrawn reports an element that is in the tree and is never drawn, as a script: selectors
// count it and match it, and neither it nor what it holds has a style or a box.
func Undrawn(n *Node) bool { return n.pipe.undrawn }

// DrawnElement reports an element that may have a style and a box: no text, and none that is
// never drawn.
func DrawnElement(n *Node) bool { return n.tag != TextTag && !Undrawn(n) }

func isUndrawnName(name string) bool { return slices.Contains(undrawnNames, name) }

// Covers reports an element that shows something of its own in place of what it holds: a
// canvas, a frame, or an svg, drawn from its markup. What it holds is in the tree, and has
// no style and no box, as in an element never drawn.
func Covers(n *Node) bool { return n.tag == Canvas || n.tag == Iframe || n.tag == Svg }
