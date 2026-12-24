//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// describedSnapType is scroll-snap-type described in three parts: read as
// its axes and strictness (readSnapType), resolved as it is, stored in the
// two fields of Snap, inherited whole, discrete when it moves.
func describedSnapType() describedFlagged[values.SnapType, values.SnapType] {
	resolve := func(_ *ctx, s values.SnapType) values.SnapType { return s }

	return describedFlagged[values.SnapType, values.SnapType]{
		resolve: resolve,
		store:   storeSnapType,
		inherit: inheritSnapType,
		anim:    anim{kind: discrete},
	}
}

// describedSnapAlign is scroll-snap-align described in three parts: read as
// its two alignments (readSnapAlign), resolved as it is, stored in the two
// fields of Snap, inherited whole, discrete when it moves.
func describedSnapAlign() describedFlagged[values.ComputedSnapAlign, values.ComputedSnapAlign] {
	resolve := func(_ *ctx, a values.ComputedSnapAlign) values.ComputedSnapAlign { return a }

	return describedFlagged[values.ComputedSnapAlign, values.ComputedSnapAlign]{
		resolve: resolve,
		store:   storeSnapAlign,
		inherit: inheritSnapAlign,
		anim:    anim{kind: discrete},
	}
}

func storeSnapType(c *computed.Computed, s values.SnapType) {
	c.Snap.Type = s.Axes
	c.Snap.Mandatory = s.Mandatory
}

func inheritSnapType(dst, src *computed.Computed) {
	dst.Snap.Type, dst.Snap.Mandatory = src.Snap.Type, src.Snap.Mandatory
}

func storeSnapAlign(c *computed.Computed, a values.ComputedSnapAlign) {
	c.Snap.AlignY = a.Y
	c.Snap.AlignX = a.X
}

func inheritSnapAlign(dst, src *computed.Computed) {
	dst.Snap.AlignX, dst.Snap.AlignY = src.Snap.AlignX, src.Snap.AlignY
}
