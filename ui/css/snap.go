package css

import (
	"maps"
	"strings"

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
	snap := func(c *computed.Computed) *computed.Snap { return &c.Snap }
	m := map[string]prop{
		propSnapType: {
			set: func(x *ctx, v []Component) {
				v = items(v)
				s := snap(x.c)
				s.Type, s.Mandatory = 0, false
				switch strings.ToLower(v[0].Text) {
				case "x", kwInline:
					s.Type = computed.SnapX
				case "y", kwBlock:
					s.Type = computed.SnapY
				case kwBoth:
					s.Type = computed.SnapX | computed.SnapY
				}
				s.Mandatory = len(v) > 1 && isWord(v[1], "mandatory")
			},
			inherit: func(dst, src *computed.Computed) {
				dst.Snap.Type, dst.Snap.Mandatory = src.Snap.Type, src.Snap.Mandatory
			},
			anim: anim{kind: discrete},
		},
		propSnapAlign: {
			set: func(x *ctx, v []Component) {
				v = items(v)
				s := snap(x.c)
				s.AlignY = snapAligns[strings.ToLower(v[0].Text)]
				s.AlignX = snapAligns[strings.ToLower(v[len(v)-1].Text)]
			},
			inherit: func(dst, src *computed.Computed) { dst.Snap.AlignX, dst.Snap.AlignY = src.Snap.AlignX, src.Snap.AlignY },
			anim:    anim{kind: discrete},
		},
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
