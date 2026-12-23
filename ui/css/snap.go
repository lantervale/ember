package css

import (
	"maps"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propSnapType             = "scroll-snap-type"
	propSnapAlign            = "scroll-snap-align"
	propSnapStop             = "scroll-snap-stop"
	propScrollBehavior       = "scroll-behavior"
	propOverscrollX          = "overscroll-behavior-x"
	propOverscrollY          = "overscroll-behavior-y"
	shortScrollPaddingInline = "scroll-padding-inline"
	shortScrollMarginInline  = "scroll-margin-inline"
	shortScrollPaddingBlock  = "scroll-padding-block"
	shortScrollMarginBlock   = "scroll-margin-block"
	kwContain                = "contain"
)

//nolint:gochecknoglobals // lookup tables
var (
	snapAligns = map[string]computed.SnapAlign{kwNone: computed.SnapNone, kwStart: computed.SnapStart,
		kwEnd:    computed.SnapEnd,
		kwCenter: computed.SnapCenter}
	overscrolls = map[string]computed.Overscroll{kwAuto: computed.OverscrollAuto, kwContain: computed.OverscrollContain,
		kwNone: computed.OverscrollNone}
)

// snapProps are the scroll-snap properties, scroll-padding, scroll-margin,
// scroll-behavior and overscroll-behavior: ui writes horizontal lines
// only, so block is y and inline x.
func snapProps() map[string]prop {
	m := map[string]prop{
		propSnapType:  snapTypeProp(),
		propSnapAlign: snapAlignProp(),
		propSnapStop: field(func(c *computed.Computed) *bool { return &c.Snap.Always },
			func(_ *ctx, v []Component) bool { return isWord(v[0], "always") }, flips[bool]()),
		propScrollBehavior: field(func(c *computed.Computed) *bool { return &c.Snap.Smooth },
			func(_ *ctx, v []Component) bool { return isWord(v[0], "smooth") }, flips[bool]()),
		propOverscrollX: keyword(func(c *computed.Computed) *computed.Overscroll { return &c.Snap.OverscrollX },
			overscrolls),
		propOverscrollY: keyword(func(c *computed.Computed) *computed.Overscroll { return &c.Snap.OverscrollY },
			overscrolls),
	}
	maps.Copy(m, sideProps("scroll-padding-", "", sizeLength,
		func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Snap.Padding }))
	maps.Copy(m, sideProps("scroll-margin-", "", anyLength,
		func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Snap.Margin }))
	return m
}
