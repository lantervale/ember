package css

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestTheSnapPropertiesComputeTheirShorthandsAndLogicalSides(t *testing.T) {
	box, area, rtl, plain := el(dom.Div, "", "a"), el(dom.Div, "", "b"), el(dom.Div, "", "b", "r"), el(dom.Div, "", "")
	s, warns := Parse("t.css", `.a { scroll-snap-type: both mandatory; scroll-padding: 10px 5% auto;
			scroll-padding-inline-start: 3px; scroll-behavior: smooth; overscroll-behavior: contain none; }
		.b { scroll-snap-type: inline; scroll-snap-align: end center; scroll-snap-stop: always;
			scroll-margin: 4px; scroll-margin-inline-start: 7px; overscroll-behavior-block: contain; }
		.r { direction: rtl; scroll-snap-align: start; }`)
	if len(warns) > 0 {
		t.Fatalf("warnings:\n%s", warnings(warns))
	}
	cascade.Compute(page(box, area, rtl, plain), []*Sheet{s})
	want := computed.Snap{Type: computed.SnapX | computed.SnapY, Mandatory: true,
		Padding: computed.Sides[computed.Length]{Top: computed.Px(10), Right: computed.Percent(5), Left: computed.Px(3)},
		Smooth:  true, OverscrollX: computed.OverscrollContain, OverscrollY: computed.OverscrollNone}
	want.Padding.Right.IsPercent = true
	if got := styleOf(box).Snap; got != want {
		t.Errorf("the container: %+v, want %+v", got, want)
	}
	want = computed.Snap{Type: computed.SnapX, AlignY: computed.SnapEnd, AlignX: computed.SnapCenter, Always: true,
		Margin: computed.Sides[computed.Length]{Top: computed.Px(4), Right: computed.Px(4), Bottom: computed.Px(4),
			Left: computed.Px(7)},
		OverscrollY: computed.OverscrollContain}
	if got := styleOf(area).Snap; got != want {
		t.Errorf("an area: %+v, want %+v", got, want)
	}
	if got := styleOf(rtl).Snap; got.AlignX != computed.SnapStart || got.AlignY != computed.SnapStart ||
		got.Margin.Right != computed.Px(7) || got.Margin.Left != computed.Px(4) {
		t.Errorf("an rtl area takes its inline start on the right: %+v", got)
	}
	if got := styleOf(plain).Snap; got != (computed.Snap{}) {
		t.Errorf("no rule: %+v", got)
	}
	for _, bad := range []string{"scroll-snap-type: mandatory", "scroll-snap-type: x y", "scroll-snap-align: left",
		"scroll-padding: -1px", "scroll-margin: 5%", "overscroll-behavior: auto auto auto", "scroll-behavior: fast"} {
		if _, w := Parse("t.css", ".x { "+bad+"; }"); len(w) == 0 {
			t.Errorf("%s: no warning", bad)
		}
	}
}
