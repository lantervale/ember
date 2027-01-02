package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func viewBoxInset(top, right, bottom, left float32) computed.ObjectViewBox {
	return computed.ObjectViewBox{
		Kind:   computed.ViewBoxInset,
		Values: [4]computed.Length{computed.Px(top), computed.Px(right), computed.Px(bottom), computed.Px(left)},
	}
}

func TestAnImgShowsItsViewBoxFilledIntoItsBox(t *testing.T) {
	img := ctl(dom.Img, 40, 30, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 0, 0, 5)
	r := pictures(img)

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10 - 40, Y: 10 - 30, W: 80, H: 60}, imgs[0].Rect,
		"the 5 by 3 view box of the 10 by 6 picture over 40 by 30: eight times wide, ten times high")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 40, H: 30}, imgs[0].Clip, "cut to the view box's place")
}

func TestAnImgsViewBoxIsPlacedByObjectFit(t *testing.T) {
	img := ctl(dom.Img, 50, 100, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 5, 0, 0)
	img.Style.ObjectFit = computed.FitContain
	img.Style.ObjectPosition = computed.TopLeft
	r := pictures(img)

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10 - 30, W: 100, H: 60}, imgs[0].Rect,
		"a 5 by 3 view box contained in 50 by 100: 50 by 30 at the top, its picture ten times over, its top 30 above it")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 50, H: 100}, imgs[0].Clip, "cut to the content box, as in Chrome")
}

func TestAnImgsEmptyViewBoxShowsItsWholePicture(t *testing.T) {
	img := ctl(dom.Img, 10, 6, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 0, 3, 0)
	r := pictures(img)

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 10, H: 6}, imgs[0].Rect)
}

func TestACanvasDrawsItsViewBoxIntoItsBox(t *testing.T) {
	w := world.New()
	win := platform.NewWindow(platform.Size(320, 200))
	w.AddEntities(win)
	w.AddPlugins(twod.Plugin{})
	w.Frame(1.0 / 60)
	c := twod.CanvasFor(w, win)
	require.NotNil(t, c)
	b, m, sizes := canvasElement(t)
	b.Node.SetAttr("width", "90")
	b.Node.SetAttr("height", "100")
	b.Style.OwnRare().ObjectViewBox = viewBoxInset(50, 0, 0, 0)

	Paint(c, tree(el(0, 0, 320, 200, nil, b)), Controls(func(*dom.Node) any { return m }))

	assert.Equal(t, []geom.Vec2{geom.V2(90, 100)}, *sizes, "drawn whole, at the scale its view box lands at")
	l := draw.FrontFor(w, win)
	require.NotNil(t, l)
	require.NotEmpty(t, l.Vertices)
	assert.Equal(t, geom.V2(25, -25), l.Vertices[len(l.Vertices)-4].Pos, "its origin above the content box")
	last := l.Batches[len(l.Batches)-1]
	assert.Equal(t, geom.Rect{X: 25, Y: 25, W: 90, H: 50}, last.Clip, "cut to its view box's place")
}

func TestAnImgIsCutToItsRoundCorners(t *testing.T) {
	img := ctl(dom.Img, 40, 30, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 0, 0, 5)
	roundCorners(img, 12)
	r := pictures(img)

	cuts := r.of("push-round")
	require.Len(t, cuts, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 40, H: 30}, cuts[0].Rect)
	assert.Equal(t, [4]float32{12, 12, 12, 12}, cuts[0].Radii)
}

func TestAnImgsPaddingLessensItsRoundCorners(t *testing.T) {
	img := ctl(dom.Img, 40, 30, "src", "arrow")
	img.Padding = box.Edges{Top: 4, Right: 4, Bottom: 4, Left: 4}
	roundCorners(img, 12)
	r := pictures(img)

	cuts := r.of("push-round")
	require.Len(t, cuts, 1)
	assert.Equal(t, geom.Rect{X: 14, Y: 14, W: 32, H: 22}, cuts[0].Rect)
	assert.Equal(t, [4]float32{8, 8, 8, 8}, cuts[0].Radii)
}

func TestAnImgInARoundedClipIsCutByBoth(t *testing.T) {
	img := ctl(dom.Img, 40, 30, "src", "arrow")
	roundCorners(img, 12)
	card := el(0, 0, 60, 60, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, img)
	roundCorners(card, 20)
	r := pictures(card)

	require.Len(t, r.of("push-round"), 1, "the card's alone: a second one would take its place")
	masks := r.of("push-mask")
	require.Len(t, masks, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 40, H: 30}, masks[0].Rect)
}

func TestAnImgInARoundedClipOfAClipPathLeavesBothBe(t *testing.T) {
	img := ctl(dom.Img, 40, 30, "src", "arrow")
	roundCorners(img, 12)
	card := el(0, 0, 60, 60, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, img)
	roundCorners(card, 20)
	cut := el(0, 0, 60, 60, clipped(circleOf(30)), card)
	r := pictures(cut)

	assert.Len(t, r.of("push-round"), 1, "the card's alone")
	for _, mask := range r.of("push-mask") {
		assert.Equal(t, geom.Rect{X: 0, Y: 0, W: 60, H: 60}, mask.Rect, "the clip-path's alone")
	}
}

func roundCorners(b *box.Box, radius float32) {
	corner := computed.Size[computed.Length]{Width: computed.Px(radius), Height: computed.Px(radius)}
	b.Style.Radius = computed.Corners[computed.Size[computed.Length]]{
		TopLeft:     corner,
		TopRight:    corner,
		BottomRight: corner,
		BottomLeft:  corner,
	}
}
