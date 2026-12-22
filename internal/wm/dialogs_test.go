package wm //nolint:testpackage // tests the World's windows emitting their answered dialogs

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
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

// popping is a backend that pops up menus, keeping the last one.
type popping struct {
	platform.Backend
	shown *platform.PopUp
}

func (p *popping) PopUpMenu(m *platform.PopUp) bool {
	p.shown = m
	return true
}

func TestAPopUpMenuClosedIsEmittedAsTheNextFrameBeginsAndRunsTheChosenItem(t *testing.T) {
	w := world.New().AddPlugins(Plugin{})
	win := platform.NewWindow()
	backend := &popping{}
	win.Attach(backend)
	w.AddEntities(win)
	var closes world.Reader[platform.PopUpMenuClosed]
	var got []platform.PopUpMenuClosed
	w.On(world.Update, "read", func(f world.Frame) {
		for c := range closes.Read(f.World) {
			got = append(got, c)
		}
	})
	ran := 0
	copyItem := menu.NewItem("Copy", menu.Action(func() { ran++ }))
	require.True(t, win.PopUpMenu([]*menu.Item{copyItem}, geom.Vec2{}))

	w.RunFrames(2)

	assert.Empty(t, got, "nothing until the user closes it")

	backend.shown.Close(copyItem)
	w.RunFrames(2)

	require.Len(t, got, 1, "emitted once")
	assert.Same(t, win, got[0].Window)
	assert.Same(t, copyItem, got[0].Item)
	assert.Equal(t, 1, ran, "the chosen item's action runs once")

	require.True(t, win.PopUpMenu([]*menu.Item{copyItem}, geom.Vec2{}))
	backend.shown.Close(nil)
	w.RunFrames(2)

	require.Len(t, got, 2)
	assert.Nil(t, got[1].Item, "a dismissed menu chose nothing")
	assert.Equal(t, 1, ran)
}
