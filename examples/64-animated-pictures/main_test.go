package main

import (
	"bytes"
	"image/gif"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheDotIsAGIFOfFourFramesThatLoopsForEver(t *testing.T) {
	movie, err := gif.DecodeAll(bytes.NewReader(dot()))

	require.NoError(t, err)
	assert.Len(t, movie.Image, 4)
	assert.Equal(t, 0, movie.LoopCount)
}

func TestAPictureThatPlaysAsItsFileSaysIsTheDefault(t *testing.T) {
	s := newScreen()

	assert.Equal(t, ui.PlayNormally, s.doc.AnimatedPictures())
}

func TestEachButtonSetsHowTheDocumentPlaysItsPictures(t *testing.T) {
	win := platform.NewWindow(platform.Size(480, 300))
	s := newScreen()
	win.Add(s.doc)
	world := ember.New().AddEntities(win)
	world.RunFrames(2)

	cases := []struct {
		button string
		want   ui.PicturePlay
		said   string
	}{
		{"once", ui.PlayOnce, "Played once, resting on the last frame"},
		{"never", ui.PlayNever, "Never moves: the first frame"},
		{"normally", ui.PlayNormally, "Playing normally"},
	}
	for _, c := range cases {
		t.Run(c.button, func(t *testing.T) {
			centre := s.doc.BorderBox(s.doc.ByID(c.button)).Center()
			click(world, win.Input(), centre)

			assert.Equal(t, c.want, s.doc.AnimatedPictures())
			assert.Equal(t, c.said, s.status.Text())
			assert.Empty(t, s.doc.Warnings())
		})
	}
}

func click(world interface{ RunFrames(int) }, in *input.State, at geom.Vec2) {
	in.SetMouse(at)
	world.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	world.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	world.RunFrames(2)
}
