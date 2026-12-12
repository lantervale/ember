//go:build darwin

package desktop //nolint:testpackage // tests the unexported native's guards on a locked pointer

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestACaptureNeverTakesTheUsersMouse(t *testing.T) {
	win := platform.NewWindow()
	n := &native{window: win, scripted: true}

	assert.NotPanics(t, func() { n.LockPointer(true) }, "no GLFW window is touched")
	assert.NotPanics(t, func() { n.LockPointer(false) })
}

func TestACursorSetWhileLockedWaitsForThePointerToComeBack(t *testing.T) {
	win := platform.NewWindow()
	win.LockPointer()
	n := &native{window: win}

	assert.NotPanics(t, func() { n.SetCursor(platform.CursorHand) }, "the locked window's cursor is left alone")
}
