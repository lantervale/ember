//ember:token-free
package css

import (
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// describedDisplay is display described in three parts: read as the display
// type and flags its word names (readDisplay), resolved as it is, since
// display needs nothing of the element, stored in the seven fields, inherited
// whole, and moved as a box that stays to the end (displayMoves).
func describedDisplay() describedFlagged[values.Display, values.Display] {
	resolve := func(_ *ctx, d values.Display) values.Display { return d }

	return describedFlagged[values.Display, values.Display]{
		read:    one(readDisplay),
		resolve: resolve,
		store:   storeDisplay,
		inherit: inheritDisplay,
		anim:    anim{kind: discrete, lerp: displayMoves},
	}
}

// displayProp is display's entry of the table, the described one.
func displayProp() prop {
	return describedDisplay().lateProp()
}

// storeDisplay writes d into the seven fields of c.
func storeDisplay(c *computed.Computed, d values.Display) {
	parts := d.Parts()
	c.Display = parts.Type
	c.ListItem = parts.ListItem
	c.FlowRoot = parts.FlowRoot
	c.Table = parts.Table
	c.TablePart = parts.TablePart
	c.Ruby = parts.Ruby
	c.WebkitBox = parts.WebkitBox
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
