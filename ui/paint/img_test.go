package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/render"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnImageFillsItsContentBoxByDefault(t *testing.T) {
	b := ctl(dom.Img, 100, 50, "src", "arrow")
	r := pictures(b)
	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 100, H: 50}, imgs[0].Rect)
}

func TestAnElementGivenAPictureDrawsItAsAnImgDoes(t *testing.T) {
	neutral := ctl(dom.Unknown, 100, 50, "src", "arrow")
	dom.SetBehaviour(neutral.Node, dom.ShowsPicture)

	imgs := pictures(neutral).of("image")

	require.Len(t, imgs, 1)
	assert.Equal(t, pictures(ctl(dom.Img, 100, 50, "src", "arrow")).of("image"), imgs)
	assert.Empty(t, pictures(ctl(dom.Unknown, 100, 50, "src", "arrow")).of("image"), "given nothing")

	pressed := ctl(dom.Img, 100, 50, "src", "arrow")
	dom.SetBehaviour(pressed.Node, dom.Press)
	assert.Empty(t, pictures(pressed).of("image"), "an img given another behaviour")
}

func TestAnImageWithoutAPictureDrawsAsChromesBrokenImage(t *testing.T) {
	broken := func(attrs ...string) *recorder {
		b := ctl(dom.Img, 100, 50, append([]string{"src", "missing"}, attrs...)...)
		r := newRecorder()
		Paint(r, tree(el(0, 0, 400, 300, nil, b)), Images(func(string) *twod.Texture { return nil }))
		return r
	}
	r := broken()
	assert.Empty(t, r.of("image"), "no picture")
	frames := r.of("border")
	require.NotEmpty(t, frames)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 100, H: 50}, frames[0].Rect,
		"without alt text, a silver frame round the box")
	assert.Equal(t, brokenFrame, frames[0].Color)
	assert.Equal(t, geom.Rect{X: 12, Y: 12, W: BrokenIcon, H: BrokenIcon}, frames[1].Rect, "and the icon inside it")

	r = broken("alt", "A crypt door")
	texts := r.of("text")
	require.Len(t, texts, 1)
	assert.Equal(t, "A crypt door", texts[0].Text, "with alt text, the text")
	assert.Equal(t, geom.V2(10+BrokenIcon, 10), texts[0].At, "after the icon at the top-left")
	assert.NotEqual(t, brokenFrame, r.of("border")[0].Color, "and no frame")

	r = broken("alt", "")
	assert.Empty(t, r.ops, "an empty alt draws nothing")
}

func TestNothingIsDrawnForAPictureOnItsWay(t *testing.T) {
	b := ctl(dom.Img, 100, 50, "src", "far", "alt", "A crypt door")
	none := func(string) *twod.Texture { return nil }
	b.Loading = true

	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)), Images(none))
	assert.Empty(t, r.ops)
}

func TestObjectFitPlacesTheNaturalPicture(t *testing.T) {
	box := geom.Rect{X: 10, Y: 10, W: 100, H: 50}
	natural := geom.V2(10, 6)
	centre := computed.BackgroundPosition{X: computed.Percent(50), Y: computed.Percent(50)}
	for _, c := range []struct {
		fit  computed.ObjectFit
		want geom.Rect
		clip bool
	}{
		{computed.FitFill, box, false},
		{computed.FitContain, geom.Rect{X: 10 + (100-50/6.0*10)/2, Y: 10, W: 50 / 6.0 * 10, H: 50}, false},
		{computed.FitCover, geom.Rect{X: 10, Y: 10 + (50-60)/2, W: 100, H: 60}, true},
		{computed.FitNone, geom.Rect{X: 10 + 45, Y: 10 + 22, W: 10, H: 6}, false},
		{computed.FitScaleDown, geom.Rect{X: 10 + 45, Y: 10 + 22, W: 10, H: 6}, false},
	} {
		got, clip := objectFit(c.fit, box, natural, centre)
		assert.InDelta(t, c.want.X, got.X, 1e-3, "fit %d", c.fit)
		assert.InDelta(t, c.want.Y, got.Y, 1e-3, "fit %d", c.fit)
		assert.InDelta(t, c.want.W, got.W, 1e-3, "fit %d", c.fit)
		assert.InDelta(t, c.want.H, got.H, 1e-3, "fit %d", c.fit)
		assert.Equal(t, c.clip, clip, "fit %d", c.fit)
	}
	small, _ := objectFit(computed.FitScaleDown, geom.Rect{W: 5, H: 3}, natural, centre)
	assert.InDelta(t, 5, small.W, 1e-3, "scale-down shrinks like contain when the picture is bigger")
	big, clip := objectFit(computed.FitNone, geom.Rect{W: 5, H: 3}, natural, centre)
	assert.True(t, clip, "none overflowing a small box is clipped")
	assert.Equal(t, float32(10), big.W)
	topLeft, _ := objectFit(computed.FitNone, box, natural, computed.BackgroundPosition{X: computed.Px(0),
		Y: computed.Px(0)})
	assert.Equal(t, geom.V2(10, 10), geom.V2(topLeft.X, topLeft.Y), "object-position 0 0")
	right, _ := objectFit(computed.FitNone, box, natural,
		computed.BackgroundPosition{X: computed.Px(4), Y: computed.Percent(50), FromRight: true})
	assert.Equal(t, float32(10+100-4-10), right.X, "right 4px")
}

func TestAnImageFollowsItsObjectFit(t *testing.T) {
	b := ctl(dom.Img, 100, 50, "src", "arrow")
	b.Style.ObjectFit = computed.FitNone
	b.Style.ObjectPosition = computed.BackgroundPosition{X: computed.Percent(50), Y: computed.Percent(50)}
	imgs := pictures(b).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10 + 45, Y: 10 + 22, W: 10, H: 6}, imgs[0].Rect, "its natural 10×6, centred")
}

func TestPixelatedPicturesSampleTheirNearestPixels(t *testing.T) {
	b := ctl(dom.Img, 100, 50, "src", "arrow")
	smooth := pictures(b).of("image")[0].Tex
	assert.Same(t, arrow, smooth, "auto: the texture as given")

	b.Style.ImageRendering = computed.RenderPixelated
	sharp := pictures(b).of("image")[0].Tex
	assert.NotSame(t, arrow, sharp)
	assert.Equal(t, render.FilterNearest, sharp.Filter)
	assert.Equal(t, render.FilterLinear, arrow.Filter, "the given texture untouched")
	assert.Same(t, arrow.Image, sharp.Image, "the same picture")
	assert.Same(t, sharp, pictures(b).of("image")[0].Tex, "one sharp copy, kept")
}

func TestABackgroundImageIsPixelatedToo(t *testing.T) {
	bg := withImage(40, 40, func(s *computed.Computed,
		_ *computed.BackgroundLayer) {
		s.ImageRendering = computed.RenderPixelated
	})
	assert.Equal(t, render.FilterNearest, pictures(bg).of("image")[0].Tex.Filter)
}

func TestATouchedPictureReachesItsSharpCopy(t *testing.T) {
	b := ctl(dom.Img, 100, 50, "src", "arrow")
	b.Style.ImageRendering = computed.RenderPixelated
	before := pictures(b).of("image")[0].Tex.Version()
	arrow.Touch()
	assert.Greater(t, pictures(b).of("image")[0].Tex.Version(), before)
}
