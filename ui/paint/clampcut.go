package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// clampReach is how far a line clamp's cut is open on its three free sides, in points.
const clampReach = 1 << 14

// clampCut is where the floats of the flow of e, whose content stands from origin, end: at the
// end of the lines of a box that has clamped them, else where the flow e is in says. It is nil
// for none, and on a scan, as Chrome lets the pointer hit a float below the cut.
func (p *painter) clampCut(e entry, origin geom.Vec2) *clip {
	if !e.b.CutsFloats || p.probing {
		return e.cut
	}

	content := e.b.ContentRect()
	left, top := origin.X+content.X-clampReach, origin.Y+content.Y-clampReach
	right, bottom := origin.X+content.X+content.W+clampReach, origin.Y+content.Y+content.H+clampReach
	switch mode := shown(e.b).Mode; {
	case mode.BlockFromRight():
		left += clampReach
	case mode.Vertical():
		right -= clampReach
	default:
		bottom -= clampReach
	}

	return p.newClip(clip{
		rect: geom.Rect{X: left, Y: top, W: right - left, H: bottom - top},
		xf:   p.s.Transform(),
	})
}

// cutByClamp has ce, a box under b with style st, end at cut where it is a float, and hands
// cut down to the floats of the same flow in it.
func (p *painter) cutByClamp(ce *entry, st *computed.Computed, b *box.Box, cut *clip) {
	if ce.b.Kind != box.Element {
		ce.cut = cut
		return
	}

	switch {
	case st.Position == computed.Absolute || st.Position == computed.FixedPosition:
		// placed out of the flow: neither cut nor in it
	case st.Float != computed.FloatNone:
		own := *cut
		// cut may be of an earlier paint, before a scroll
		own.parent, own.by, own.xf = ce.clip, ce.b, p.shifted(cut)
		ce.clip = p.newClip(own)
	case !st.KeepsFloats() && !atomicInline(st) && !holdsItems(st) && st.Mode == shown(b).Mode:
		ce.cut = cut
	}
}
