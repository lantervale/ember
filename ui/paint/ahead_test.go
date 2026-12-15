package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/style"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rowedPage is scrolledPage's viewport, its body given a 20-point row every
// 100 points down the page, each with a background.
func rowedPage(y float32) *box.Tree {
	tr, _ := scrolledPage(y, nil)
	body := tr.Root.Children[0].Children[0]
	body.Children = body.Children[:0]
	for i := range 9 {
		body.Append(el(0, float32(100*i+50), 380, 20, func(s *style.Computed) { s.Background = blue }))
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
	tr := rowedPage(0)
	frame := Frame{Ahead: geom.V2(0, 300)}

	r := newRecorder()
	Paint(r, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))

	assert.Equal(t, []float32{60, 160, 260, 360, 460, 560}, rowsPainted(r),
		"the rows of the viewport and of a screen below")
	assert.Equal(t, geom.Rect{X: 0, Y: -300, W: 385, H: 900}, fills(r)[1].Clip, "the viewport's clip grows with it")
}

func TestAPaintAheadMakesTheViewportsBarsAChunkDrawnAgainEachFrame(t *testing.T) {
	tr := rowedPage(0)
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
