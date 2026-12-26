package ui_test

import (
	"testing"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestALockedPointerNeitherHoversNorClicks(t *testing.T) {
	b := html.Button(ui.Text("B"))
	l := liveDoc(t, b)
	l.win.LockPointer()

	l.clickAt(b)

	assert.Empty(t, l.clicks, "a locked pointer turns a camera, it presses nothing")
	assert.False(t, l.win.Input().PointerCaptured(), "the ui does not take the pointer of a game that locked it")

	l.win.UnlockPointer()
	l.clickAt(b)

	assert.Len(t, l.clicks, 1, "given back, the pointer clicks again")
}
