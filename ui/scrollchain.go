package ui

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// scrollContainers are the scroll containers that move b as they scroll, b included,
// innermost first, the viewport last. One that holds an absolute or a fixed box but does not
// place it does not move it, and is left out, as in Chrome.
func scrollContainers(b *box.Box) []*box.Box {
	var out []*box.Box
	var unplaced *computed.Computed
	for ; b != nil; b = b.Parent {
		if b.Kind != box.Element && b.Kind != box.Viewport || b.Node == nil || b.Style == nil {
			continue
		}
		if b.Kind != box.Viewport && unplaced != nil && !places(b.Style, unplaced) {
			if placedByInline(b, unplaced) {
				unplaced = nil
			}
			continue
		}

		o := b.Style.Overflow
		if scrolls(o.Width) || scrolls(o.Height) {
			out = append(out, b)
		}
		unplaced = nil
		if outOfFlow(b.Style) && !placedByInline(b, b.Style) {
			unplaced = b.Style
		}
	}

	return out
}

// placedByInline reports whether an inline element round b is the containing block of a box
// in b, or of b itself, of style st.
func placedByInline(b *box.Box, st *computed.Computed) bool {
	return st.Position == computed.Absolute && !st.InTopLayer() && b.InPositionedInline()
}

// scrollContainersRound are those of b without b itself.
func scrollContainersRound(b *box.Box) []*box.Box {
	held := scrollContainers(b)
	if len(held) > 0 && held[0] == b {
		return held[1:]
	}

	return held
}

func outOfFlow(st *computed.Computed) bool {
	return st.InTopLayer() || st.Position == computed.Absolute || st.Position == computed.FixedPosition
}

// places reports whether a box of style st is the containing block of one below it of style
// below, out of the flow. The viewport alone places what is in the top layer.
func places(st, below *computed.Computed) bool {
	if below.InTopLayer() {
		return false
	}
	if st.HoldsFixed() {
		return true
	}

	return below.Position == computed.Absolute && st.Position != computed.Static
}
