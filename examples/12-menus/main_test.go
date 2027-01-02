package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui/align"
)

// opened is the notes app in a window, as main opens it.
func opened(t *testing.T) (*notes, *platform.Window, func(int)) {
	t.Helper()
	n := newNotes()
	bar := kit.MenuBarOf(n.menus)
	win := platform.NewWindow(
		platform.Size(640, 400),
		platform.Menus(n.menus),
	)
	win.Add(n.document(bar))
	w := ember.New().AddEntities(win).AddSystems(bar)
	w.RunFrames(2)
	require.Empty(t, n.doc.Warnings())
	require.Empty(t, align.Check(n.doc))

	return n, win, w.RunFrames
}

// item is the item of the window's menus titled title.
func item(t *testing.T, menus *menu.Menu, title string) *menu.Item {
	t.Helper()
	for _, top := range menus.Items() {
		for _, it := range top.Submenu().Items() {
			if it.Title() == title {
				return it
			}
		}
	}
	t.Fatalf("no item %q", title)
	return nil
}

func TestTheWindowShowsItsMenus(t *testing.T) {
	n, win, _ := opened(t)

	assert.Same(t, n.menus, win.Menus())
}

// Save is greyed out until the note changes, and again once saved.
func TestSaveFollowsTheNote(t *testing.T) {
	n, win, frames := opened(t)
	save := item(t, n.menus, "Save")
	require.True(t, save.Disabled())

	n.doc.Focus(n.note)
	frames(1)
	win.Input().AddText('!')
	frames(2)
	assert.False(t, save.Disabled())

	assert.True(t, save.Activate())
	assert.True(t, save.Disabled())
	assert.Equal(t, "Saved", n.status.Text())
}

func TestNewEmptiesTheNote(t *testing.T) {
	n, _, frames := opened(t)

	item(t, n.menus, "New").Activate()
	frames(1)

	assert.Empty(t, n.doc.Value(n.note))
	assert.Equal(t, "New note", n.status.Text())
}

func TestWrapChecksAndUnchecksItself(t *testing.T) {
	n, _, _ := opened(t)
	wrap := item(t, n.menus, "Wrap")

	wrap.Activate()
	assert.False(t, wrap.Checked())
	wrap.Activate()
	assert.True(t, wrap.Checked())
}

func TestAboutSaysWhatTheProgramIs(t *testing.T) {
	n, _, frames := opened(t)
	about := item(t, n.menus, "About Notes")
	require.Equal(t, menu.About, about.Role())

	about.Activate()
	frames(1)

	assert.Equal(t, "Notes, a window with menus of its own", n.status.Text())
}
