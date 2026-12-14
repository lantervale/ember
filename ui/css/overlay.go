package css

import (
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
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
// closed slot shows nothing, and overlay follows the top layer.
func byNode(c *style.Computed, n *dom.Node) {
	if closedSlot(n) {
		c.Display = style.DisplayNone
	}
	c.Overlay = overlayOf(n)
}

// overlayDeclared is what a declaration of overlay computes to: what the
// browser's sheet says over it.
func overlayDeclared(x *ctx, _ []Component) string {
	if x.node == nil {
		return ""
	}
	return overlayOf(x.node)
}

// overlayText is overlay as getComputedStyle writes it.
func overlayText(s *style.Computed) string {
	if s.Overlay == "" {
		return kwNone
	}
	return s.Overlay
}
