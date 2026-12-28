package cascade //nolint:testpackage // tests the unexported interpolations

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestOnlyShapesAlikeAddUp(t *testing.T) {
	circle := func(radius float32) computed.ClipPath {
		length := computed.ShapeRadius{Side: computed.RadiusLength, Length: computed.Px(radius)}

		return computed.ClipPath{Shape: computed.ShapeCircle, Radius: [2]computed.ShapeRadius{length}}
	}
	inset := computed.ClipPath{Shape: computed.ShapeInset, Inset: computed.All(computed.Px(5))}

	sum, added := addClip(circle(10), circle(30), false)
	assert.True(t, added)
	assert.Equal(t, computed.Px(40), sum.Radius[0].Length)

	replaced, added := addClip(circle(10), inset, false)
	assert.False(t, added)
	assert.Equal(t, inset, replaced, "the shape added replaces one of another kind")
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
