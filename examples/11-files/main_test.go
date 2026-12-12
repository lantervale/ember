package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// app is the notes app as main builds it, headless: without a backend a
// dialog waits for the test to answer it, as the user would.
type app struct {
	world  *world.World
	notes  *notes
	auto   *automation.Automation
	window *platform.Window
}

func newApp(t *testing.T) *app {
	t.Helper()
	win := platform.NewWindow(platform.Size(640, 440))
	n := newNotes(win)
	auto := automation.New(automation.Recording())
	w := ember.New(ember.Automation(auto)).
		AddEntities(win).
		AddSystems(&files{notes: n})
	w.RunFrames(2)
	return &app{world: w, notes: n, auto: auto, window: win}
}

// press presses the button id, and returns the dialog it asked.
func (a *app) press(t *testing.T, id string) *platform.FileDialog {
	t.Helper()
	before := a.notes.lastAsked
	a.auto.Queue(id, automation.ActPress, nil)
	a.world.RunFrames(3)
	asked := a.notes.lastAsked
	require.NotNil(t, asked, "pressing %s asks a dialog", id)
	require.NotSame(t, before, asked)
	return asked
}

func (a *app) status() string { return a.notes.status.Text() }

func TestOpenAsksTheSystemForATextFileAndShowsIt(t *testing.T) {
	a := newApp(t)
	path := filepath.Join(t.TempDir(), "hello.txt")
	require.NoError(t, os.WriteFile(path, []byte("Hello, ember."), 0o600))

	dialog := a.press(t, "notes/open")

	assert.False(t, dialog.Saving())
	assert.Equal(t, []string{"txt", "md"}, dialog.FileTypes())
	assert.Same(t, a.window, dialog.Window())

	dialog.Answer(path)
	a.world.RunFrames(2)

	assert.Equal(t, "Hello, ember.", a.notes.doc.Value(a.notes.note))
	assert.Equal(t, "Opened "+path+".", a.status())
}

func TestSaveAsksTheSystemWhereAndWritesTheNoteThere(t *testing.T) {
	a := newApp(t)
	a.notes.doc.SetValue(a.notes.note, "Saved by a test.")
	path := filepath.Join(t.TempDir(), "notes.txt")

	dialog := a.press(t, "notes/save")

	assert.True(t, dialog.Saving())
	assert.Equal(t, "notes.txt", dialog.SuggestedName())

	dialog.Answer(path)
	a.world.RunFrames(2)

	written, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "Saved by a test.", string(written))
	assert.Equal(t, "Saved "+path+".", a.status())
}

func TestACancelledDialogChangesNothing(t *testing.T) {
	a := newApp(t)
	a.notes.doc.SetValue(a.notes.note, "Kept.")

	dialog := a.press(t, "notes/open")
	dialog.Answer()
	a.world.RunFrames(2)

	assert.Equal(t, "Kept.", a.notes.doc.Value(a.notes.note))
	assert.Equal(t, "Cancelled.", a.status())
}

func TestAFileTheSystemHandsOverIsOpened(t *testing.T) {
	a := newApp(t)
	path := filepath.Join(t.TempDir(), "finder.txt")
	require.NoError(t, os.WriteFile(path, []byte("From the Finder."), 0o600))

	opened := platform.FilesOpened{Paths: []string{path}}
	world.Emit(a.world, opened)
	a.world.RunFrames(2)

	assert.Equal(t, "From the Finder.", a.notes.doc.Value(a.notes.note))
}

func TestALinkTheSystemHandsOverIsShown(t *testing.T) {
	a := newApp(t)

	link := platform.LinkOpened{URL: "ember-notes://hello"}
	world.Emit(a.world, link)
	a.world.RunFrames(2)

	assert.Equal(t, "Asked to open ember-notes://hello.", a.status())
}
