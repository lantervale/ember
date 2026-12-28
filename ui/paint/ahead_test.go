package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"image"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rowedPage is scrolledPage's viewport, its body given a 20-point row every
// 100 points down the page, each with a background.
func rowedPage() *box.Tree {
	tr, _ := scrolledPage(0, nil)
	body := tr.Root.Children[0].Children[0]
	body.Children = body.Children[:0]
	for i := range 9 {
		body.Append(el(0, float32(100*i+50), 380, 20, func(s *computed.Computed) { s.Background = blue }))
	}
	body.Scrollbar = geom.Vec2{}
	tr.Root.Scrollbar = geom.V2(15, 0)
	return tr
}

// rowsPainted are the y positions of the rows painted, in the root's space.
func rowsPainted(r *recorder) []float32 {
	var ys []float32
	for _, f := range fills(r) {
		if f.Rect.H == 20 {
			ys = append(ys, f.Rect.Y)
		}
	}
	return ys
}

func TestAPaintAheadDrawsWhatAScrollWouldBringIntoView(t *testing.T) {
	tr := rowedPage()
	frame := Frame{Ahead: geom.V2(0, 300)}

	r := newRecorder()
	Paint(r, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))

	assert.Equal(t, []float32{60, 160, 260, 360, 460, 560}, rowsPainted(r),
		"the rows of the viewport and of a screen below")
	assert.Equal(t, geom.Rect{X: 0, Y: -300, W: 400, H: 900}, fills(r)[1].Clip,
		"the viewport's clip grows with it, from the window's edges and not from its bars'")
}

func TestAPaintAheadMakesTheViewportsBarsAChunkDrawnAgainEachFrame(t *testing.T) {
	tr := rowedPage()
	var set LiveSet
	frame := Frame{Ahead: geom.V2(0, 300), Live: &set}

	c, list := onCanvas(t)
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	before := len(list().Vertices)

	require.True(t, set.Any(), "the bars are a chunk")
	require.Len(t, set.Gaps(), 1)
	FillGap(c, &set, 0, 0)
	assert.Greater(t, len(list().Vertices), before, "drawn again in their gap")
}

func TestAViewportsScrollIsOnWholeDevicePixelsAnElementsAsItIs(t *testing.T) {
	p := &painter{scale: 2}
	port := &box.Box{Kind: box.Viewport, Scroll: geom.V2(0, 10.3)}
	el := &box.Box{Kind: box.Element, Scroll: geom.V2(0, 10.3)}

	assert.Equal(t, geom.V2(0, 10.5), p.scrollOf(port), "21 pixels, not 20.6")
	assert.Equal(t, geom.V2(0, 10.3), p.scrollOf(el), "an element scrolls as it is")
	p.scale = 0
	assert.Equal(t, geom.V2(0, 10.3), p.scrollOf(port), "nothing known of the pixels, nothing snapped")
}

// tiledPage is scrolledPage, its body given a picture repeating from the
// page's top-left as the canvas's, as WPT's background-root tests give it.
func tiledPage() *box.Tree {
	tr, _ := scrolledPage(0, func(s *computed.Computed) {
		stacked(s, computed.BackgroundLayer{Image: computed.Image{Source: "tile"}, Position: computed.TopLeft})
	})

	return tr
}

// tilesShowing are r's pictures showing in any part of window, where their
// clips let them.
func tilesShowing(r *recorder, window geom.Rect) []op {
	var out []op
	for _, o := range r.of("image") {
		if shows(intersect(o.Rect, o.Clip), window) {
			out = append(out, o)
		}
	}

	return out
}

func TestACanvasPictureInThePaintAheadIsTiledInTheWindowAsAPaintOfTheWindowIs(t *testing.T) {
	tile := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	images := Images(func(string) *twod.Texture { return tile })
	window := geom.Rect{W: 400, H: 300}

	whole := newRecorder()
	Paint(whole, tiledPage(), Viewport(window), images)
	ahead := newRecorder()
	frame := Frame{Ahead: geom.V2(400, 300)}
	Paint(ahead, tiledPage(), Viewport(window), Each(&frame), images)

	require.Greater(t, len(whole.of("image")), 1000, "the window alone is tiled one copy at a time")
	assert.Equal(t, tilesShowing(whole, window), tilesShowing(ahead, window),
		"the paint ahead draws in the window the tiles a paint of the window draws, the same triangles")
	assert.Greater(t, len(ahead.of("image")), len(whole.of("image")), "and reaches past it")
}
