package dom

import "github.com/lantervale/ember/internal/dom"

// For reading web pages: AttachShadow gives the element n a shadow tree and is its root, a
// fragment that holds nothing yet. The root is no child of n, and nothing that reads n's own
// tree goes in: not Node.Children, Node.Text or Node.ByID. It goes where n goes. ember does not
// draw it: n shows its own children.
//
// It panics when n is no element, or has a shadow tree already.
func AttachShadow(n *Node) *Node { return dom.AttachShadow(n) }

// For reading web pages: ShadowOf is the root of n's shadow tree, nil for none.
func ShadowOf(n *Node) *Node { return dom.ShadowOf(n) }

// For reading web pages: HostOf is the element a shadow root is of, nil for any other node.
func HostOf(root *Node) *Node { return dom.HostOf(root) }

// For reading web pages: AssignedTo are the children of the host that a slot of its shadow tree
// takes, in the order of the page; nil for none, and for a slot in no shadow tree. A child asks for
// a slot's name by its attribute slot; one without that attribute, and a text, for the slot without
// a name. The first slot of a name takes them all.
//
// It goes by name only: slots a script fills by hand (slotAssignment: "manual") are the
// program's to keep. It is worked out at each call, so ask once for a loop.
func AssignedTo(slot *Node) []*Node { return dom.AssignedTo(slot) }

// For reading web pages: SlotOf is the slot that takes n, a child of a host, by name as
// AssignedTo; nil for none. It is worked out at each call.
func SlotOf(n *Node) *Node { return dom.SlotOf(n) }
