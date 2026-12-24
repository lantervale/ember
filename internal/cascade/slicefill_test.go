package cascade //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

func slice(v float32, fill bool) *computed.Computed {
	c := computed.Blank()
	c.OwnRare().MaskBorder.Image.Fill = fill
	c.OwnRare().MaskBorder.Image.Slice = computed.Sides[computed.ImageSlice]{
		Top:    computed.ImageSlice{V: v},
		Right:  computed.ImageSlice{V: v},
		Bottom: computed.ImageSlice{V: v},
		Left:   computed.ImageSlice{V: v},
	}
	return c
}

func TestASliceOfOneFillMovesKeepingIt(t *testing.T) {
	p := longhands[properties.Index[computed.PropMaskBorderSlice]].prop
	dst := computed.Blank()

	ok := p.anim.lerp(dst, slice(0, true), slice(40, true), 0.5)

	if !ok || !dst.MaskBorder.Image.Fill || dst.MaskBorder.Image.Slice.Top.V != 20 {
		t.Errorf("%v %+v", ok, dst.MaskBorder.Image)
	}
}

func TestSlicesOfTwoFillsFlip(t *testing.T) {
	p := longhands[properties.Index[computed.PropMaskBorderSlice]].prop
	dst := computed.Blank()

	ok := p.anim.lerp(dst, slice(0, true), slice(40, false), 0.5)

	if ok {
		t.Errorf("a fill and a slice without moved: %+v", dst.MaskBorder.Image)
	}
}
