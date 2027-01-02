package dom

import "github.com/lantervale/ember/internal/dom"

// For reading web pages: MarkDefined says that n, an element of a name with a dash as x-menu, is
// built by the page's class of that name. From then on :defined holds for it in the sheets, and
// :not(:defined) no more. It counts for no other element: each is defined as it is made.
func MarkDefined(n *Node) { dom.MarkDefined(n) }
