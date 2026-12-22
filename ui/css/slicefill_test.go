package css //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/style"
)

func slice(v float32, fill bool) *style.Computed {
	c := style.Blank()
	c.OwnRare().MaskBorder.Image.Fill = fill
	c.OwnRare().MaskBorder.Image.Slice = style.Sides[style.ImageSlice]{
		Top:    style.ImageSlice{V: v},
		Right:  style.ImageSlice{V: v},
		Bottom: style.ImageSlice{V: v},
		Left:   style.ImageSlice{V: v},
	}
	return c
}

func TestASliceOfOneFillMovesKeepingIt(t *testing.T) {
	p := longhands[orderIndex[propMaskBorderSlice]].prop
	dst := style.Blank()

	ok := p.anim.lerp(dst, slice(0, true), slice(40, true), 0.5)

	if !ok || !dst.MaskBorder.Image.Fill || dst.MaskBorder.Image.Slice.Top.V != 20 {
		t.Errorf("%v %+v", ok, dst.MaskBorder.Image)
	}
}

func TestSlicesOfTwoFillsFlip(t *testing.T) {
	p := longhands[orderIndex[propMaskBorderSlice]].prop
	dst := style.Blank()

	ok := p.anim.lerp(dst, slice(0, true), slice(40, false), 0.5)

	if ok {
		t.Errorf("a fill and a slice without moved: %+v", dst.MaskBorder.Image)
	}
}
