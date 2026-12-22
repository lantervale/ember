package css //nolint:testpackage // tests the unexported interpolations

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func clipOf(t *testing.T, value string) computed.ClipPath {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetStyle("clip-path: " + value)
	Compute(page(d), nil)
	return styleOf(d).ClipPath
}

func TestShapesAlikeAddUpValueByValue(t *testing.T) {
	for _, tc := range [][3]string{
		{"ellipse(10px 20px at 30px 40px)", "ellipse(40px 30px at 20px 10px)", "ellipse(50px 50px at 50px 50px)"},
		{"inset(1px 2px round 10px)", "inset(3px round 5px)", "inset(4px 5px round 15px)"},
		{"polygon(evenodd, 10px 20px)", "polygon(evenodd, 30px 40px)", "polygon(evenodd, 40px 60px)"},
	} {
		sum, ok := addClip(clipOf(t, tc[0]), clipOf(t, tc[1]), false)

		if got := ClipPathCSS(sum); !ok || got != tc[2] {
			t.Errorf("%s + %s: %q %v, want %q", tc[0], tc[1], got, ok, tc[2])
		}
	}
}

func TestShapesOfTwoKindsDoNotAddUp(t *testing.T) {
	under := clipOf(t, "circle(10px)")
	over := clipOf(t, "inset(5px)")

	got, ok := addClip(under, over, false)

	if ok || ClipPathCSS(got) != "inset(5px)" {
		t.Errorf("%q %v, want the shape added to replace the other", ClipPathCSS(got), ok)
	}
}

func TestBorderImageWidthsAndSlicesAddUpSideBySide(t *testing.T) {
	widths := imageWidths.add
	slices := imageSlices.add
	w := computed.ImageWidth{Kind: computed.WidthTimes, V: 1}
	s := computed.ImageSlice{V: 10}

	wSum, wOK := widths(computed.Sides[computed.ImageWidth]{Top: w, Right: w, Bottom: w, Left: w},
		computed.Sides[computed.ImageWidth]{Top: w, Right: w, Bottom: w, Left: w}, false)
	sSum, sOK := slices(computed.Sides[computed.ImageSlice]{Top: s, Right: s, Bottom: s, Left: s},
		computed.Sides[computed.ImageSlice]{Top: s, Right: s, Bottom: s, Left: s}, false)

	if !wOK || wSum.Top.V != 2 || !sOK || sSum.Left.V != 20 {
		t.Errorf("widths %+v %v, slices %+v %v", wSum, wOK, sSum, sOK)
	}
}
