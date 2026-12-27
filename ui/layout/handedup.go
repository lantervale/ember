package layout

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// atomicsHandUp reports whether an atomic inline inside a span holds a positioned box
// that waits for a containing block round it.
func (c *inlineContent) atomicsHandUp() bool {
	return slices.ContainsFunc(c.runs, func(r *textRun) bool {
		return r.atomic != nil && r.span >= 0 && len(r.atomic.node.pendingOOF) > 0
	})
}

// containHandedUp gives the absolute boxes the atomic inlines hand up the containing
// block of the nearest positioned span round each inline, where there is one. The
// candidates are the layout cache's, so they are changed in a copy.
func (c *inlineContent) containHandedUp(cb size) {
	for _, r := range c.runs {
		if r.atomic == nil || r.span < 0 || len(r.atomic.node.pendingOOF) == 0 {
			continue
		}
		area, ok := c.positionedArea(r.span, cb)
		if !ok {
			continue
		}

		waiting := slices.Clone(r.atomic.node.pendingOOF)
		for i := range waiting {
			if waiting[i].position == computed.Absolute {
				waiting[i].area = &area
			}
		}
		r.atomic.node.pendingOOF = waiting
	}
}
