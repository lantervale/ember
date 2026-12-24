//ember:token-free
package css

import (
	"maps"

	"github.com/lantervale/ember/internal/computed"
)

const (
	kwContain = "contain"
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
