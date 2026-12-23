//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// computedDisplay is display as the computed style keeps it, in seven
// fields: the display type the element lays out as, and what its word says
// beside it, a list item's marker, a flow root, a table and its part, a
// ruby part, a -webkit-box. The zero value is inline.
type computedDisplay struct {
	display   computed.Display
	listItem  bool
	flowRoot  bool
	table     bool
	tablePart computed.TablePart
	ruby      computed.RubyPart
	webkitBox bool
}

// describedDisplay is display described in three parts: read as the display
// type and flags its word names (readDisplay), resolved as it is, since
// display needs nothing of the element, stored in the seven fields, inherited
// whole, and moved as a box that stays to the end (displayMoves).
func describedDisplay() describedFlagged[computedDisplay, computedDisplay] {
	resolve := func(_ *ctx, d computedDisplay) computedDisplay { return d }

	return describedFlagged[computedDisplay, computedDisplay]{
		read:    one(readDisplay),
		resolve: resolve,
		store:   storeDisplay,
		inherit: inheritDisplay,
		anim:    anim{kind: discrete, lerp: displayMoves},
	}
}

// displayProp is display's entry of the table, the described one.
func displayProp() prop {
	return describedDisplay().prop()
}

// storeDisplay writes d into the seven fields of c.
func storeDisplay(c *computed.Computed, d computedDisplay) {
	c.Display = d.display
	c.ListItem = d.listItem
	c.FlowRoot = d.flowRoot
	c.Table = d.table
	c.TablePart = d.tablePart
	c.Ruby = d.ruby
	c.WebkitBox = d.webkitBox
}

func inheritDisplay(dst, src *computed.Computed) {
	dst.Display, dst.ListItem, dst.FlowRoot, dst.Table = src.Display, src.ListItem, src.FlowRoot, src.Table
	dst.TablePart, dst.WebkitBox = src.TablePart, src.WebkitBox
	dst.Ruby = src.Ruby
}

// displayMoves is display at t between a's and b's: b's where the box is
// b's (boxed), else a's, whole.
func displayMoves(dst, a, b *computed.Computed, t float32) bool {
	src := a
	if boxed(a, b, t) {
		src = b
	}
	inheritDisplay(dst, src)

	return true
}

// boxed reports whether display at t between a's and b's is b's: as
// any discrete value from halfway, but all inside the interval when a's is
// none and b's is not, and none of it when b's is none and a's is not, so
// the element shows a box all along.
func boxed(a, b *computed.Computed, t float32) bool {
	switch none := computed.DisplayNone; {
	case t <= 0:
		return false
	case t >= 1:
		return true
	case a.Display == none && b.Display != none:
		return true
	case b.Display == none && a.Display != none:
		return false
	}

	return t >= 0.5
}
