package twod //nolint:testpackage // white-box: shares twod's test helpers, reaches unexported state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
)

// scaled draws the whole window into a picture at scale times its pixels,
// with a picture nested in it, and shows both.
type scaled struct {
	Item
	scale       float32
	outer, kept *Picture
}

func (s *scaled) Draw(c *Canvas) {
	c.BeginScaledPicture(s.scale)
	c.Rect(geom.Rect{W: 800, H: 600}, color.White)
	c.BeginPicture()
	c.Rect(geom.Rect{X: 100, Y: 100, W: 200, H: 100}, color.White)
	s.kept = c.EndPicture(0)
	c.DrawPicture(s.kept)
	s.outer = c.EndPicture(0)
	c.DrawPicture(s.outer)
}

// A picture begun at a scale is drawn at that fraction of the window's
// pixels, and so is every picture begun in it, a blur's or a backdrop's:
// shown, it covers the same points, stretched smooth.
func TestAScaledPictureAndThePicturesInItDrawAtThatFractionOfThePixels(t *testing.T) {
	w, win, front := app()
	s := &scaled{Item: Base(), scale: 0.5}
	win.Add(Build(s, "scaled"))
	w.RunFrames(1)

	passes := draw.PassesFor(w, win)
	require.Len(t, passes, 2)
	outer, inner := passes[1], passes[0]
	assert.Equal(t, [2]int{400, 300}, [2]int{outer.Width, outer.Height}, "half the window's 800×600 pixels")
	assert.Equal(t, geom.V2(800, 600), outer.Screen, "over its points")
	assert.Equal(t, Linear, outer.Target.Filter)
	assert.Equal(t, 0.5, float64(inner.Width)/float64(inner.Screen.X), "the nested picture at the same fraction")
	assert.Equal(t, geom.Rect{W: 800, H: 600}, s.outer.Rect())
	assert.Equal(t, s.outer.Rect(), shownAt(front.Unindexed()[:6]))
}

// A scale of 1 or more, or of 0 or less, begins a picture as BeginPicture
// does, at the surface's own pixels.
func TestAScaledPictureAtOneIsAPicture(t *testing.T) {
	for _, f := range []float32{1, 2, 0, -1} {
		w, win, _ := app()
		s := &scaled{Item: Base(), scale: f}
		win.Add(Build(s, "scaled"))
		w.RunFrames(1)
		outer := draw.PassesFor(w, win)[1]
		assert.Equal(t, [2]int{800, 600}, [2]int{outer.Width, outer.Height}, "scale %v", f)
	}
}
