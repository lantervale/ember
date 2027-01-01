package twod //nolint:testpackage // white-box: shares twod's test helpers, reaches unexported state

import (
	"image"
	"runtime"
	"slices"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
)

// album draws each of its photos in a picture of its own.
type album struct {
	Item

	photos []*Texture
}

func (a *album) Draw(c *Canvas) {
	for _, photo := range a.photos {
		c.BeginPicture()
		c.Image(geom.Rect{W: 20, H: 20}, photo, geom.Rect{W: 1, H: 1}, color.White)
		c.DrawPicture(c.EndPicture(0))
	}
}

// TestAPictureDrawnNoMoreIsHeldByNothingOfItsCanvas has photos drawn in a picture each, then fewer: the
// room that the canvas keeps for its pictures must not hold the last photo.
func TestAPictureDrawnNoMoreIsHeldByNothingOfItsCanvas(t *testing.T) {
	for name, photos := range map[string]int{"the only one": 1, "the last of three": 3} {
		t.Run(name, func(t *testing.T) {
			w, win, _ := app()
			a := &album{Item: Base()}
			win.Add(Build(a, "album"))
			for range photos {
				photo := image.NewRGBA(image.Rect(0, 0, 8, 8))
				a.photos = append(a.photos, NewTexture(photo))
			}
			gone := weak.Make(a.photos[photos-1])
			w.RunFrames(1)
			require.NotNil(t, gone.Value())

			a.photos = slices.Clone(a.photos[:photos-1])
			w.RunFrames(2)
			runtime.GC()

			assert.Nil(t, gone.Value())
			runtime.KeepAlive(w)
		})
	}
}

// TestAPictureIsDrawnAfterAReplayWhoseKeptPassesWereLetGoOf replays a drawing of two pictures in a
// canvas that has drawn none since, and draws another after it.
func TestAPictureIsDrawnAfterAReplayWhoseKeptPassesWereLetGoOf(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	drawn := func() {
		c.BeginPicture()
		c.Rect(geom.Rect{W: 40, H: 20}, color.White)
		c.DrawPicture(c.EndPicture(0))
	}
	m := c.Mark()
	drawn()
	drawn()
	var r Recording
	require.True(t, c.Keep(m, &r))

	c.resetPictures()
	c.dropSpares()
	require.Empty(t, c.kept)
	require.True(t, c.Replay(&r))
	replayed := len(c.ended)
	drawn()

	require.Len(t, c.ended, replayed+1)
	for _, pass := range r.passes {
		assert.NotSame(t, pass, c.ended[replayed], "the new picture has a pass of its own")
	}
}
