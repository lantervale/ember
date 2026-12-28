package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

func invertFilter() computed.Filter { return computed.Filter{Kind: computed.Invert, Amount: 1} }

func shadowFilter() computed.Filter {
	return computed.Filter{Kind: computed.DropShadow, Shadow: computed.Shadow{X: 50, Color: green}}
}

func filterImage(repeat computed.BackgroundRepeat, filters ...computed.Filter) func(s *computed.Computed) {
	return func(s *computed.Computed) {
		s.BackgroundImages = []computed.Image{{Gradient: computed.Solid(red), Filters: filters}}
		s.BackgroundSizes = []computed.BackgroundSize{{Width: computed.Px(20), Height: computed.Px(20)}}
		s.BackgroundRepeats = []computed.BackgroundRepeat{repeat}
	}
}

func TestAFilterImageIsDrawnApartAndShownThroughItsFiltersInItsBox(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filterImage(computed.BackgroundRepeat{}, invertFilter())))))

	assert.Equal(t, "push 10, begin, push 10, pop, end 0, show(matrix), pop", r.steps())
	assert.Len(t, gradientsDrawn(r.ops), 25, "every tile in the one picture")
}

func TestADropShadowOfAFilterImageIsCutToThePicture(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filterImage(computed.NoRepeat, shadowFilter())))))

	clips := opsOf(r.ops, "push")
	require.Len(t, clips, 3)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 100, H: 100}, clips[0].Rect, "the element's box")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 20, H: 20}, clips[1].Rect, "the picture's")
	assert.Equal(t, geom.Rect{X: -40, Y: -40, W: 200, H: 200}, clips[2].Rect,
		"drawn as far as the shadow reads, past the box")
}

func TestAFilterImageRepeatedOneWayIsCutAlongTheOther(t *testing.T) {
	r := newPicturing()
	across := computed.BackgroundRepeat{X: computed.TileRepeat, Y: computed.TileNoRepeat}
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filterImage(across, shadowFilter())))))

	clips := opsOf(r.ops, "push")
	require.Len(t, clips, 3)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 100, H: 20}, clips[1].Rect)
}

func TestFiltersOfAnImageFollowADropShadowOverTheTwo(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil,
		el(10, 10, 100, 100, filterImage(computed.NoRepeat, shadowFilter(), invertFilter())))))

	assert.Equal(t, "push 10, push 10, begin, begin, push -40, pop, "+
		"end 50, show(shadow), show(), end 0, show(matrix), pop, pop", r.steps())
}

func TestAFilterImageIsShownInItsRoundedCorners(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, func(s *computed.Computed) {
		filterImage(computed.BackgroundRepeat{}, invertFilter())(s)
		c := computed.Size[computed.Length]{Width: computed.Px(8), Height: computed.Px(8)}
		s.Radius = computed.Corners[computed.Size[computed.Length]]{TopLeft: c, TopRight: c, BottomRight: c, BottomLeft: c}
	}))))

	assert.Equal(t, "round 10, begin, push 10, pop, end 0, show(matrix), pop", r.steps())
}

func TestAFilterImageOnAPlainSurfaceIsDrawnUnfiltered(t *testing.T) {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filterImage(computed.NoRepeat, invertFilter())))))

	assert.Len(t, gradientsDrawn(r.ops), 1)
}

func opsOf(ops []op, kind string) []op {
	var out []op
	for _, o := range ops {
		if o.Kind == kind {
			out = append(out, o)
		}
	}

	return out
}
