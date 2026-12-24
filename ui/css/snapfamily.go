//ember:token-free
package css

import (
	"maps"

	"github.com/lantervale/ember/internal/computed"
)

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
		resolve: resolve,
		store:   storeSnapAlign,
		inherit: inheritSnapAlign,
		anim:    anim{kind: discrete},
	}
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

// snapProps are the scroll snap, scroll padding and scroll margin properties'
// engine rows.
// snapProps are the scroll-snap properties, scroll-padding, scroll-margin,
// scroll-behavior and overscroll-behavior: ui writes horizontal lines
// only, so block is y and inline x.
func snapProps() map[string]engineProp {
	m := map[string]engineProp{
		propSnapType:  describedSnapType().engine(),
		propSnapAlign: describedSnapAlign().engine(),
		propSnapStop: describedPlain(
			func(c *computed.Computed) *bool { return &c.Snap.Always },
			flips[bool](),
		).engine(),
		propScrollBehavior: describedPlain(
			func(c *computed.Computed) *bool { return &c.Snap.Smooth },
			flips[bool](),
		).engine(),
		propOverscrollX: describedKeyword(
			func(c *computed.Computed) *computed.Overscroll { return &c.Snap.OverscrollX },
		).engine(),
		propOverscrollY: describedKeyword(
			func(c *computed.Computed) *computed.Overscroll { return &c.Snap.OverscrollY },
		).engine(),
	}
	maps.Copy(m, sideProps("scroll-padding-", "", sizeLength,
		func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Snap.Padding }))
	maps.Copy(m, sideProps("scroll-margin-", "", anyLength,
		func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Snap.Margin }))
	return m
}
