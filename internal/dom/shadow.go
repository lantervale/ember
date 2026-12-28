package dom

import "fmt"

// A shadow tree hangs on an element, its host, and is none of its children: its root is a
// fragment with no parent, as a template's content is. Nothing that reads the host's tree goes
// in, and the engine draws none yet: a host shows its own children.

// AttachShadow gives the element n a shadow tree and is its root, an empty fragment.
//
// It panics when n is no element, or has one already.
func AttachShadow(n *Node) *Node {
	if !IsElement(n) {
		panic(fmt.Sprintf("dom: AttachShadow: a %s is no element", n.TagName()))
	}
	if ShadowOf(n) != nil {
		panic(fmt.Sprintf("dom: AttachShadow: the %s has a shadow tree already", n.TagName()))
	}

	root := NewOfKind(KindFragment, "", "")
	root.pipe.SetHangsOn(n)
	n.pipe.SetShadowRoot(root)

	return root
}

// ShadowOf is the root of n's shadow tree, nil for none.
func ShadowOf(n *Node) *Node { return n.pipe.ShadowRoot() }

// HostOf is the element a shadow root is of, nil for another node, a template's content among
// them.
func HostOf(root *Node) *Node {
	host := root.pipe.HangsOn()
	if host == nil || ShadowOf(host) != root {
		return nil
	}

	return host
}

// hangsIn reports whether n is below above at any depth, a fragment being below what it hangs
// on: the host of a shadow tree, or the template of a content.
func (n *Node) hangsIn(above *Node) bool {
	for n != nil {
		up := n.parent
		if up == nil {
			up = n.pipe.HangsOn()
		}
		if up == above {
			return true
		}
		n = up
	}

	return false
}

// SlotOf is the slot of a shadow tree that takes n, a child of its host: the first in the tree
// of the name n asks for. It is nil for none, and for a node whose parent has no shadow tree.
func SlotOf(n *Node) *Node {
	if n.parent == nil || !IsChild(n) || n.isAside() {
		return nil
	}
	root := ShadowOf(n.parent)
	if root == nil {
		return nil
	}

	return slotIn(root, slotAsked(n))
}

// AssignedTo are the children of the host that slot takes, in their order: those that ask for
// its name, where it is the first slot of its tree to have it. It is nil for none, and for a
// slot in no shadow tree.
func AssignedTo(slot *Node) []*Node {
	if !isSlot(slot) {
		return nil
	}
	root := slot
	for root.parent != nil {
		root = root.parent
	}
	host := HostOf(root)
	name := slotName(slot)
	if host == nil || slotIn(root, name) != slot {
		return nil
	}

	var taken []*Node
	for c := range ChildrenOf(host) {
		if slotAsked(c) == name {
			taken = append(taken, c)
		}
	}

	return taken
}

// slotIn is the first slot of that name below n, in the order of the tree, nil for none.
func slotIn(n *Node, name string) *Node {
	for c := FirstChild(n); c != nil; c = NextSibling(c) {
		if isSlot(c) && slotName(c) == name {
			return c
		}
		if found := slotIn(c, name); found != nil {
			return found
		}
	}

	return nil
}

func isSlot(n *Node) bool { return IsElement(n) && n.is <= inXHTML && n.TagName() == "slot" }

// slotName is the name of a slot, "" for one without.
func slotName(slot *Node) string {
	name, _ := slot.Attr("name")

	return name
}

// slotAsked is the name of the slot a child of a host asks for, "" for the one without a name,
// which is all a text can ask for.
func slotAsked(n *Node) string {
	name, _ := n.Attr("slot")

	return name
}
