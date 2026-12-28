package html

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// Iframe is an iframe element showing child, a Document of the program's
// own making, in its content box (decision 0103): child lays out at the
// box's size, which its @media rules are answered for, is clipped to it
// and drawn where the element stands in its Document's paint order.
// The element is replaced, 300 by 150 with a 2px inset border unless
// CSS, its width and height attributes or frameborder="0" say otherwise.
// A nil child shows nothing in the box.
//
// The pointer is child's only where the element is what its Document
// finds under it, the wheel scrolls child until it can scroll no
// further, then the Document around it, and the keys go to child while
// the element holds the focus. Tab walks from the Document into child
// and out of it again. ember fetches nothing for it: what child holds
// is the program's to build.
func Iframe(child *ui.Document, args ...ui.Arg) *ui.Node {
	n := element(dom.Iframe, args)
	dom.Data(n).SetFrame(child)
	return n
}
