//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// computedSnapType is scroll-snap-type as the computed style keeps it, in
// two fields: the axes a scroller snaps on, none for none, and whether it
// must (mandatory) rather than may (proximity).
type computedSnapType struct {
	axes      computed.SnapAxes
	mandatory bool
}

// computedSnapAlign is scroll-snap-align as the computed style keeps it, in
// two fields: the block alignment, y, and the inline one, x.
type computedSnapAlign struct {
	y, x computed.SnapAlign
}

// describedSnapType is scroll-snap-type described in three parts: read as
// its axes and strictness (readSnapType), resolved as it is, stored in the
// two fields of Snap, inherited whole, discrete when it moves.
func describedSnapType() describedFlagged[computedSnapType, computedSnapType] {
	resolve := func(_ *ctx, s computedSnapType) computedSnapType { return s }

	return describedFlagged[computedSnapType, computedSnapType]{
		read:    readSnapType,
		resolve: resolve,
		store:   storeSnapType,
		inherit: inheritSnapType,
		anim:    anim{kind: discrete},
	}
}

// describedSnapAlign is scroll-snap-align described in three parts: read as
// its two alignments (readSnapAlign), resolved as it is, stored in the two
// fields of Snap, inherited whole, discrete when it moves.
func describedSnapAlign() describedFlagged[computedSnapAlign, computedSnapAlign] {
	resolve := func(_ *ctx, a computedSnapAlign) computedSnapAlign { return a }

	return describedFlagged[computedSnapAlign, computedSnapAlign]{
		read:    readSnapAlign,
		resolve: resolve,
		store:   storeSnapAlign,
		inherit: inheritSnapAlign,
		anim:    anim{kind: discrete},
	}
}

// snapTypeProp is scroll-snap-type's entry of the table, the described one.
func snapTypeProp() prop {
	return describedSnapType().lateProp()
}

// snapAlignProp is scroll-snap-align's entry of the table, the described one.
func snapAlignProp() prop {
	return describedSnapAlign().lateProp()
}

func storeSnapType(c *computed.Computed, s computedSnapType) {
	c.Snap.Type = s.axes
	c.Snap.Mandatory = s.mandatory
}

func inheritSnapType(dst, src *computed.Computed) {
	dst.Snap.Type, dst.Snap.Mandatory = src.Snap.Type, src.Snap.Mandatory
}

func storeSnapAlign(c *computed.Computed, a computedSnapAlign) {
	c.Snap.AlignY = a.y
	c.Snap.AlignX = a.x
}

func inheritSnapAlign(dst, src *computed.Computed) {
	dst.Snap.AlignX, dst.Snap.AlignY = src.Snap.AlignX, src.Snap.AlignY
}
