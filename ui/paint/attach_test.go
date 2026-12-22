package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
)

func TestTheCanvasPictureIsPlacedInTheRootsBox(t *testing.T) {
	root := el(24, 14, 300, 200, func(s *computed.Computed) {
		stacked(s, computed.BackgroundLayer{Image: computed.Image{Source: "arrow"}, Repeat: computed.NoRepeat,
			Position: computed.TopLeft})
	})
	root.Border = box.Edges{Top: 2, Left: 3}
	r := newRecorder()
	Paint(r, tree(root), Viewport(geom.Rect{W: 400, H: 300}),
		Images(func(string) *twod.Texture { return arrow }))
	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.V2(27, 16), geom.V2(imgs[0].Rect.X, imgs[0].Rect.Y), "in html's padding box, not the window")
}

func TestAFixedPictureUnderATransformIsPlacedInItsBox(t *testing.T) {
	b := withImage(100, 50, func(_ *computed.Computed,
		l *computed.BackgroundLayer) {
		l.Attachment = computed.AttachFixed
	})
	turned := el(20, 30, 200, 100, func(s *computed.Computed) {
		s.Transform = []computed.TransformOp{{Kind: computed.Translate}}
	}, b)
	imgs := pictures(turned).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.V2(30, 40), geom.V2(imgs[0].Rect.X, imgs[0].Rect.Y), "as if it scrolled")

	imgs = pictures(withImage(100, 50, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Attachment = computed.AttachFixed
	})).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.V2(0, 0), geom.V2(imgs[0].Rect.X, imgs[0].Rect.Y), "in the viewport without one")
}

func TestAFixedPictureIsPlacedInTheWindowNotThePaintAhead(t *testing.T) {
	b := withImage(100, 50, func(_ *computed.Computed,
		l *computed.BackgroundLayer) {
		l.Attachment = computed.AttachFixed
	})
	frame := Frame{Ahead: geom.V2(0, 300)}

	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)), Each(&frame), Images(func(string) *twod.Texture { return arrow }))

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.V2(0, 0), geom.V2(imgs[0].Rect.X, imgs[0].Rect.Y), "the window's corner, not a screen above")
	assert.True(t, frame.Fixed, "the paint says so: placed by a scroll, the frame would move it")
}

func TestTheCanvasPictureFixedIsPlacedInTheWindowNotThePaintAhead(t *testing.T) {
	root := el(0, 0, 300, 200, func(s *computed.Computed) {
		stacked(s, computed.BackgroundLayer{Image: computed.Image{Source: "arrow"}, Repeat: computed.NoRepeat,
			Position: computed.TopLeft, Attachment: computed.AttachFixed})
	})
	frame := Frame{Ahead: geom.V2(0, 300)}

	r := newRecorder()
	Paint(r, tree(root), Viewport(geom.Rect{W: 400, H: 300}), Each(&frame),
		Images(func(string) *twod.Texture { return arrow }))

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.V2(0, 0), geom.V2(imgs[0].Rect.X, imgs[0].Rect.Y))
	assert.True(t, frame.Fixed)
}

func TestAPaintSaysNothingOfPicturesThatScroll(t *testing.T) {
	images := Images(func(string) *twod.Texture { return arrow })
	frame := Frame{Ahead: geom.V2(0, 300)}
	Paint(newRecorder(), tree(el(0, 0, 400, 300, nil, withImage(100, 50, nil))), Each(&frame), images)
	assert.False(t, frame.Fixed, "a picture that scrolls")

	fixed := withImage(100, 50, func(_ *computed.Computed,
		l *computed.BackgroundLayer) {
		l.Attachment = computed.AttachFixed
	})
	turned := el(20, 30, 200, 100, func(s *computed.Computed) {
		s.Transform = []computed.TransformOp{{Kind: computed.Translate}}
	}, fixed)
	frame = Frame{Ahead: geom.V2(0, 300)}
	Paint(newRecorder(), tree(el(0, 0, 400, 300, nil, turned)), Each(&frame), images)
	assert.False(t, frame.Fixed, "under a transform it is placed in its box, as a scrolling one")
}
