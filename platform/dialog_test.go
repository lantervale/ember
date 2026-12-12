package platform_test

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// shower is a backend that shows file dialogs: it keeps the last one
// asked, for the test to answer as the system would.
type shower struct {
	platform.Backend
	shown *platform.FileDialog
}

func (s *shower) ShowFileDialog(d *platform.FileDialog) { s.shown = d }

// blind is a backend that has no file dialog to show.
type blind struct{ platform.Backend }

func TestADialogReadsBackItsOptions(t *testing.T) {
	open := platform.NewOpenDialog(
		platform.FileTypes("png", ".JPG"),
		platform.Multiple(),
		platform.StartIn("/tmp"),
	)

	assert.False(t, open.Saving())
	assert.Equal(t, []string{"png", "jpg"}, open.FileTypes(), "file types are extensions without their dot, in lower case")
	assert.True(t, open.Multiple())
	assert.False(t, open.Folders())
	assert.Equal(t, "/tmp", open.StartIn())

	save := platform.NewSaveDialog(
		platform.SuggestedName("level.tmj"),
	)

	assert.True(t, save.Saving())
	assert.Equal(t, "level.tmj", save.SuggestedName())
	assert.Empty(t, save.FileTypes(), "no file types: any file")

	folder := platform.NewOpenDialog(
		platform.Folders(),
	)

	assert.True(t, folder.Folders())
}

func TestADialogAskedOverAWindowIsShownByItsBackend(t *testing.T) {
	win := platform.NewWindow()
	backend := &shower{}
	win.Attach(backend)
	open := platform.NewOpenDialog()

	win.Ask(open)

	require.Same(t, open, backend.shown, "the backend shows it")
	assert.Same(t, win, open.Window())
	assert.False(t, open.Answered())
	assert.Empty(t, win.TakeAnswered(), "nothing answered yet")

	open.Answer("/tmp/a.png", "/tmp/b.png")

	assert.True(t, open.Answered())
	assert.Equal(t, []string{"/tmp/a.png", "/tmp/b.png"}, open.Paths())
	assert.Equal(t, []*platform.FileDialog{open}, win.TakeAnswered())
	assert.Empty(t, win.TakeAnswered(), "an answer is taken once")
}

func TestACancelledDialogAnswersNoPath(t *testing.T) {
	win := platform.NewWindow()
	win.Attach(&shower{})
	save := platform.NewSaveDialog()

	win.Ask(save)
	save.Answer()

	assert.True(t, save.Answered())
	assert.Empty(t, save.Paths())
	assert.Equal(t, []*platform.FileDialog{save}, win.TakeAnswered())
}

func TestADialogNoBackendCanShowIsAnsweredWithNoPathAtOnce(t *testing.T) {
	win := platform.NewWindow()
	win.Attach(&blind{})
	open := platform.NewOpenDialog()

	win.Ask(open)

	assert.True(t, open.Answered(), "the program never waits on a dialog that cannot show")
	assert.Empty(t, open.Paths())
	assert.Equal(t, []*platform.FileDialog{open}, win.TakeAnswered())
}

func TestADialogWithoutABackendWaitsForItsAnswer(t *testing.T) {
	win := platform.NewWindow()
	open := platform.NewOpenDialog()

	win.Ask(open)

	assert.False(t, open.Answered(), "a test answers in the system's place")

	open.Answer("/tmp/a.png")

	assert.Equal(t, []*platform.FileDialog{open}, win.TakeAnswered())
}

func TestADialogIsAnsweredOnce(t *testing.T) {
	win := platform.NewWindow()
	open := platform.NewOpenDialog()
	win.Ask(open)

	open.Answer("/tmp/a.png")
	open.Answer("/tmp/b.png")

	assert.Equal(t, []string{"/tmp/a.png"}, open.Paths(), "the first answer stands")
	assert.Len(t, win.TakeAnswered(), 1)
}
