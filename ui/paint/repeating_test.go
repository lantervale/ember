package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"image"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dot is a one-pixel picture, as the 1×1 PNGs pages tile over a box.
//
//nolint:gochecknoglobals // the tests' fixed values; Go has no constant pictures
var dot = twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 1, 1)), twod.Encoded())

func dotted(b *box.Box) *recorder {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)), Images(func(string) *twod.Texture { return dot }))
	return r
}

func TestATinyPictureTiledPastTheCapFillsItsBoxInOneDraw(t *testing.T) {
	b := withImage(200, 200, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = computed.BackgroundRepeat{}
	})
	imgs := dotted(b).of("image")
	require.Len(t, imgs, 1, "one draw, not one a copy")
	drawn := imgs[0]
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 200, H: 200}, drawn.Rect, "over the whole box")
	assert.Equal(t, geom.Rect{X: 0, Y: 0, W: 200, H: 200}, drawn.UV, "a copy of the picture a tile")
	require.NotNil(t, drawn.Tex)
	assert.True(t, drawn.Tex.Repeat, "read past its edges as its own copies")
	assert.Same(t, dot.Image, drawn.Tex.Image, "the picture itself")
	assert.False(t, dot.Repeat, "the page's own texture is left as it is")
}

func TestTheRepeatingDrawStartsAtThePlacedCopy(t *testing.T) {
	b := withImage(200, 200, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = computed.BackgroundRepeat{}
		l.Position = computed.BackgroundPosition{X: computed.Px(4), Y: computed.Px(3)}
	})
	imgs := dotted(b).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 200, H: 200}, imgs[0].Rect)
	assert.Equal(t, geom.Rect{X: -4, Y: -3, W: 200, H: 200}, imgs[0].UV,
		"the copies before the placed one are read before the picture")
}

func TestARowOfTinyCopiesPastTheCapIsOneDrawToo(t *testing.T) {
	b := withImage(5000, 10, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = repeatX
	})
	imgs := dotted(b).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 5000, H: 1}, imgs[0].Rect, "one row, the picture's own height")
	assert.Equal(t, geom.Rect{X: 0, Y: 0, W: 5000, H: 1}, imgs[0].UV)
}

func TestFewCopiesAreStillDrawnOneByOne(t *testing.T) {
	b := withImage(20, 20, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = computed.BackgroundRepeat{}
	})
	imgs := dotted(b).of("image")
	require.Len(t, imgs, 400, "twenty across, twenty down")
	for _, o := range imgs {
		assert.Equal(t, whole, o.UV)
	}
}

func TestAPixelatedTinyPictureKeepsItsTieBiasInOneDraw(t *testing.T) {
	b := withImage(200, 200, func(s *computed.Computed, l *computed.BackgroundLayer) {
		s.ImageRendering = computed.RenderPixelated
		l.Repeat = computed.BackgroundRepeat{}
	})
	imgs := dotted(b).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: -tieBias, Y: -tieBias, W: 200, H: 200}, imgs[0].UV)
	assert.Equal(t, render.FilterNearest, imgs[0].Tex.Filter, "the repeating copy is sampled as the picture is")
}

func TestARepeatingCopySharesItsPictureAndFollowsIt(t *testing.T) {
	src := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 2, 2)), twod.Encoded(), twod.Pixelated())

	c := repeating(src)
	require.NotSame(t, src, c)
	assert.True(t, c.Repeat)
	assert.Same(t, src.Image, c.Image)
	assert.True(t, c.Encoded(), "a UI picture stays encoded")
	assert.Equal(t, render.FilterNearest, c.Filter)
	assert.Same(t, c, repeating(src), "made once")

	before := c.Version()
	src.Touch()
	assert.Greater(t, repeating(src).Version(), before, "touched whenever its source has been")

	src.Image = image.NewRGBA(image.Rect(0, 0, 3, 3))
	assert.Same(t, src.Image, repeating(src).Image, "given its source's new picture")

	already := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	already.Repeat = true
	assert.Same(t, already, repeating(already), "a texture that repeats already is itself")
}
