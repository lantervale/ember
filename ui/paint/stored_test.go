package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"image"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageOrientationNoneDrawsAPictureAsStored(t *testing.T) {
	upright := twod.NewTexture(image.NewNRGBA(image.Rect(0, 0, 3, 5)), twod.Encoded())
	b := withImage(40, 40, func(s *computed.Computed, _ *computed.BackgroundLayer) {
		s.ImageOrientation = computed.OrientNone
	})
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)),
		Images(func(string) *twod.Texture { return upright }),
		Orientations(func(string) int { return 6 }))

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.V2(5, 3), imgs[0].Tex.Size(), "turned back: its sides as stored")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 5, H: 3}, imgs[0].Rect)
	assert.True(t, imgs[0].Tex.Encoded())
}

func TestFromImageAndAnUnturnedPictureDrawThePictureItself(t *testing.T) {
	upright := twod.NewTexture(image.NewNRGBA(image.Rect(0, 0, 3, 5)))
	assert.Same(t, upright, stored(upright, 1), "never turned")
	assert.Same(t, stored(upright, 6), stored(upright, 6), "made once")

	b := withImage(40, 40, nil)
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)),
		Images(func(string) *twod.Texture { return upright }),
		Orientations(func(string) int { return 6 }))
	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Same(t, upright, imgs[0].Tex, "from-image")
}
