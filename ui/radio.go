package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// A radio is an input of type radio, grouped with the others of its name
// and its form owner (decision 0152), or an element of role radio, grouped by its nearest
// role=radiogroup ancestor and checked by aria-checked="true" (WAI-ARIA's
// radio group). Either way a click or Activate checks it and unchecks the
// rest of its group, the arrows move the check along the group, wrapping,
// and only the group's checked one (else its first) is in the Tab order.

func isAriaRadio(n *Node) bool { return roleOf(n) == "radio" }

// isRadio reports whether n is a radio of either kind.
func (d *Document) isRadio(n *Node) bool {
	if n == nil || n.IsText() {
		return false
	}
	return d.radioInput(n) || isAriaRadio(n)
}

// radioInput reports whether n is a radio input, and not another element that plays one.
func (d *Document) radioInput(n *Node) bool {
	_, ok := d.machine(n).(*control.Radio)

	return ok
}

// radioGroup is the radios n is checked among, in tree order.
func (d *Document) radioGroup(n *Node) []*Node {
	if isAriaRadio(n) {
		scope := dom.ParentOf(n)
		for ; scope != nil; scope = dom.ParentOf(scope) {
			if roleOf(scope) == "radiogroup" {
				break
			}
		}
		if scope == nil {
			return []*Node{n}
		}
		var out []*Node
		dom.Walk(scope, func(c *Node) bool {
			if !c.IsText() && isAriaRadio(c) {
				out = append(out, c)
			}
			return !c.IsText()
		})
		return out
	}
	if !hasName(n) {
		return []*Node{n}
	}
	k := radioKeyOf(n)
	var out []*Node
	d.grouped++
	dom.Walk(d.rootOf(n), func(c *Node) bool {
		if c.IsText() {
			return false
		}
		if _, ok := d.machine(c).(*control.Radio); ok {
			if hasName(c) && radioKeyOf(c) == k {
				out = append(out, c)
			}
		}
		return true
	})
	return out
}

// rootOf is the page for what is in it, and for any other node the top of the tree it is in.
func (d *Document) rootOf(n *Node) *Node {
	page := d.top()
	if dom.IsWithin(n, page) {
		return page
	}
	for dom.ParentOf(n) != nil {
		n = dom.ParentOf(n)
	}

	return n
}

// settleRadios leaves one radio checked in each named group of the page, as HTML does when a
// checked one comes into a group: the last that came. It looks again once the page changed.
func (d *Document) settleRadios() {
	if d.radiosSettled == dom.Changes() {
		return
	}
	var named []*Node
	dom.Walk(d.top(), func(n *Node) bool {
		if d.namedRadio(n) {
			named = append(named, n)
		}

		return !n.IsText()
	})
	d.settleAmong(named)
	d.radiosSettled = dom.Changes()
}

// settleAmong is settleRadios with the page's controls, in tree order, at hand.
func (d *Document) settleAmong(controls []*Node) {
	checked := map[radioKey][]*Node{}
	for _, n := range controls {
		if radio, ok := d.machine(n).(*control.Radio); ok && radio.Checked && hasName(n) {
			key := radioKeyOf(n)
			checked[key] = append(checked[key], n)
		}
	}

	chosen := map[radioKey]*Node{}
	for key, group := range checked {
		chosen[key] = d.lastCome(group, d.chosen[key])
		for _, n := range group {
			if n != chosen[key] {
				d.setRadio(n, false)
			}
		}
	}
	d.chosen = chosen
}

// lastCome is the last of group, the checked radios of one name, that is not the one chosen so
// far.
func (d *Document) lastCome(group []*Node, sofar *Node) *Node {
	last := group[len(group)-1]
	if last == sofar && len(group) > 1 {
		return group[len(group)-2]
	}

	return last
}

// hasName reports whether the radio input n has a name to be grouped by: an empty one is none.
func hasName(n *Node) bool {
	name, _ := n.Attr("name")

	return name != ""
}

// namedRadio reports whether n is a radio input grouped by its name.
func (d *Document) namedRadio(n *Node) bool {
	if dom.TagOf(n) != dom.Input || isAriaRadio(n) || !hasName(n) {
		return false
	}
	_, ok := d.machine(n).(*control.Radio)
	return ok
}

// walkedGroup is radioGroup(n) for retarget, which places every radio
// each time: a named input's group is read from the radios its last walk
// of the tree found, not by a walk of its own. The list lives until the
// next call.
func (d *Document) walkedGroup(n *Node) []*Node {
	name, _ := n.Attr("name")
	if isAriaRadio(n) || name == "" {
		return d.radioGroup(n)
	}
	d.group = d.group[:0]
	k := radioKeyOf(n)
	for _, c := range d.radios {
		if radioKeyOf(c) == k {
			d.group = append(d.group, c)
		}
	}
	return d.group
}

// radioChecked reports whether the radio n is checked.
func (d *Document) radioChecked(n *Node) bool {
	if r, ok := d.machine(n).(*control.Radio); ok {
		if r.Checked && hasName(n) {
			d.settleRadios()
		}

		return r.Checked
	}
	v, _ := n.Attr("aria-checked")
	return v == attrTrue
}

// setRadio checks or unchecks the radio n, without events.
func (d *Document) setRadio(n *Node, on bool) {
	if r, ok := d.machine(n).(*control.Radio); ok {
		r.Checked = on
		d.sync(n, r)
		return
	}
	if on {
		n.SetAttr("aria-checked", attrTrue)
	} else {
		n.SetAttr("aria-checked", "false")
	}
}

// chooseRadio checks the radio n and unchecks the rest of its group, without events.
func (d *Document) chooseRadio(n *Node) {
	d.settleRadios()
	for _, other := range d.radioGroup(n) {
		d.setRadio(other, other == n)
	}
	if d.namedRadio(n) && dom.IsWithin(n, d.top()) {
		d.chosen[radioKeyOf(n)] = n
	}
}

// checkRadio checks n and unchecks the rest of its group, emitting Edited
// and Changed when it wasn't checked.
func (d *Document) checkRadio(n *Node) {
	if disabledField(n) || d.radioChecked(n) {
		return
	}
	d.chooseRadio(n)
	d.fire(n, control.Input|control.Changed)
}

// radioArrow moves the check from the focused radio n along its group for
// i, an arrow, focusing the radio it lands on; false for other intents.
func (d *Document) radioArrow(n *Node, i control.Intent) bool {
	var step int
	switch i {
	case control.Down, control.Right:
		step = 1
	case control.Up, control.Left:
		step = -1
	case control.None, control.Activate, control.Back, control.Home, control.End, control.PageUp, control.PageDown:
		return false
	}
	group := d.radioGroup(n)
	at := -1
	for k, o := range group {
		if o == n {
			at = k
		}
	}
	if at < 0 || len(group) < 2 {
		return true
	}
	for k := 1; k < len(group); k++ {
		next := group[(at+step*k+len(group)*k)%len(group)]
		if disabledField(next) || dom.BorderBoxOf(next).W == 0 {
			continue
		}
		d.moveFocus(func() bool { return d.focus.Set(next, true) })
		d.checkRadio(next)
		return true
	}
	return true
}

// radioTabIndex is the tabindex a radio takes in the Tab order: -1 (click
// and arrows only) unless it is its group's checked one, or its first
// when none is.
func (d *Document) radioTabIndex(n *Node, group []*Node, i int) int {
	for _, o := range group {
		if d.radioChecked(o) {
			if o == n {
				return i
			}
			return -1
		}
	}
	for _, o := range group {
		if !disabledField(o) {
			if o == n {
				return i
			}
			return -1
		}
	}
	return i
}

func radioState(n *Node, on bool) { dom.SetState(n, dom.Checked, on) }
