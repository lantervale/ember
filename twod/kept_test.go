package twod //nolint:testpackage // white-box: shares twod's test helpers

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/stretchr/testify/assert"
)

// keeper is a drawer that draws what it drew the frame before, and says
// so, as a Document replaying its recording.
type keeper struct {
	Item
}

func (k *keeper) Draw(u *Canvas) { u.Window().DrewKept() }

func TestAWindowKeepsItsFrameOnlyWhenItsDrawersKeptTheirs(t *testing.T) {
	w, win, _ := app()

	assert.False(t, win.FrameKept(), "nothing drew")

	k := &keeper{Item: Base()}
	win.Add(k)
	w.AddEntities(k)
	w.RunFrames(1)

	assert.True(t, win.FrameKept(), "the one drawer kept its drawing")

	sprite := NewSprite(atlas(8, 8), At(10, 10))
	win.Add(sprite)
	w.AddEntities(sprite)
	w.RunFrames(1)

	assert.False(t, win.FrameKept(), "a sprite is drawn afresh")

	w.RemoveEntity(sprite)
	w.RunFrames(1)

	assert.True(t, win.FrameKept())
}

func TestACameraFeedingATextureDrawsAfresh(t *testing.T) {
	w, win, _ := app()
	k := &keeper{Item: Base()}
	tex := NewRenderTexture(64, 64)
	cam := NewCamera(Into(tex))
	win.Add(k, cam)
	w.AddEntities(k, cam)
	w.RunFrames(1)

	assert.False(t, win.FrameKept())
	assert.Equal(t, geom.V2(64, 64), tex.Size())
}
