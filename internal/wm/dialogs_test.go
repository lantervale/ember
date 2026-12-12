package wm //nolint:testpackage // tests the World's windows emitting their answered dialogs

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnAnsweredDialogIsEmittedAsTheNextFrameBegins(t *testing.T) {
	w := world.New().AddPlugins(Plugin{})
	win := platform.NewWindow()
	w.AddEntities(win)
	var answers world.Reader[platform.DialogAnswered]
	var got []platform.DialogAnswered
	w.On(world.Update, "read", func(f world.Frame) {
		for a := range answers.Read(f.World) {
			got = append(got, a)
		}
	})
	open := platform.NewOpenDialog()
	win.Ask(open)

	w.RunFrames(2)

	assert.Empty(t, got, "nothing until the user answers")

	open.Answer("/tmp/a.png")
	w.RunFrames(2)

	require.Len(t, got, 1, "emitted once")
	assert.Same(t, win, got[0].Window)
	assert.Same(t, open, got[0].Dialog)
	assert.Equal(t, []string{"/tmp/a.png"}, got[0].Paths)
}
