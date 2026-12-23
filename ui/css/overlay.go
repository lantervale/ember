package css

import (
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

const propOverlay = "overlay"

var _ = writes(propOverlay, overlayText, always)

// overlayOf is overlay as the browser's sheet sets it, !important over
// any page's: auto for an element of the top layer (an open popover, a
// modal dialog), "" for none on every other. A page's own overlay is read
// and lost under it, as in Chrome, and with both ends of a transition
// alike nothing moves it.
func overlayOf(n *dom.Node) string {
	if s := n.State(); s.Has(dom.PopoverOpen) || s.Has(dom.Modal) {
		return kwAuto
	}
	return ""
}

// byNode sets what the browser holds of an element over any sheet: a
// closed slot shows nothing, and an element of the top layer is overlay:
// auto, where a static or relative position computes to absolute and
// display: contents to block, as CSS Positioned Layout says and Chrome
// does. One that left the top layer keeps the overlay its cascade gives,
// none, or auto while a transition of overlay holds it there.
func byNode(c *computed.Computed, n *dom.Node) {
	if closedSlot(n) {
		c.Display = computed.DisplayNone
	}
	if top := overlayOf(n); top != "" {
		c.Overlay = top
	}
	if !c.InTopLayer() {
		return
	}
	switch c.Position {
	case computed.Static, computed.Relative, computed.Sticky:
		c.Position = computed.Absolute
	case computed.Absolute, computed.FixedPosition:
	}
	if c.Display == computed.Contents {
		c.Display = computed.Block
	}
}

// overlayDeclared is what a declaration of overlay computes to: what the
// browser's sheet says over it.
func overlayDeclared(x *ctx, _ []Component) string {
	if x.node == nil {
		return ""
	}
	x.perNode = true
	return overlayOf(x.node)
}

// overlayText is overlay as getComputedStyle writes it.
func overlayText(s *computed.Computed) string {
	if s.Overlay == "" {
		return kwNone
	}
	return s.Overlay
}
