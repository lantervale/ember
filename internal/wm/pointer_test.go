package wm //nolint:testpackage // tests the World's windows emitting a pointer the system took back

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
)

func TestAPointerTheSystemTookBackIsEmittedOnce(t *testing.T) {
	w := world.New().AddPlugins(Plugin{})
	win := platform.NewWindow()
	w.AddEntities(win)
	var unlocked world.Reader[platform.PointerUnlocked]
	var got []platform.PointerUnlocked
	w.On(world.Update, "read", func(f world.Frame) {
		for u := range unlocked.Read(f.World) {
			got = append(got, u)
		}
	})
	win.LockPointer()
	w.RunFrames(1)

	win.UnlockPointer()
	w.RunFrames(2)

	assert.Empty(t, got, "the program gave it back itself")

	win.LockPointer()
	win.SetFocused(false)
	w.RunFrames(2)

	assert.Equal(t, []platform.PointerUnlocked{{Window: win}}, got)
}
