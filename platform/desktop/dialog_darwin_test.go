//go:build darwin

package desktop //nolint:testpackage // tests the unexported hand-back of AppKit's answers

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestAppKitsAnswerReachesItsDialog(t *testing.T) {
	d := platform.NewOpenDialog(platform.Multiple())
	lastShown++
	number := lastShown
	shown[number] = &shownDialog{dialog: d}

	dialogPath(number, "/tmp/a.png")
	dialogPath(number, "/tmp/b.png")

	assert.False(t, d.Answered(), "the paths come one by one, then the end")

	dialogDone(number)

	assert.True(t, d.Answered())
	assert.Equal(t, []string{"/tmp/a.png", "/tmp/b.png"}, d.Paths())
	assert.NotContains(t, shown, number, "an answered dialog is forgotten")
}

func TestAPanelCancelledAnswersNoPath(t *testing.T) {
	d := platform.NewSaveDialog()
	lastShown++
	number := lastShown
	shown[number] = &shownDialog{dialog: d}

	dialogDone(number)

	assert.True(t, d.Answered())
	assert.Empty(t, d.Paths())
}

func TestACaptureShowsNoDialog(t *testing.T) {
	n := &native{scripted: true}
	d := platform.NewOpenDialog()

	n.ShowFileDialog(d)

	assert.True(t, d.Answered(), "nobody is there to answer it")
	assert.Empty(t, d.Paths())
}
