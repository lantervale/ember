package platform_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

// locker is a backend that locks the pointer, and says whether it is.
type locker struct {
	platform.Backend
	locked bool
}

func (l *locker) LockPointer(on bool) { l.locked = on }

func TestAWindowLocksThePointerThroughItsBackend(t *testing.T) {
	win := platform.NewWindow()
	backend := &locker{}
	win.Attach(backend)

	win.LockPointer()

	assert.True(t, win.PointerLocked())
	assert.True(t, backend.locked)
	assert.True(t, win.Input().PointerLocked(), "its input reads the pointer as locked")

	win.UnlockPointer()

	assert.False(t, win.PointerLocked())
	assert.False(t, backend.locked)
	assert.False(t, win.Input().PointerLocked())
	assert.False(t, win.TakePointerLost(), "the program gave it back itself")
}

func TestABackendThatCannotLockLeavesThePointerFree(t *testing.T) {
	win := platform.NewWindow()
	win.Attach(&blind{})

	win.LockPointer()

	assert.False(t, win.PointerLocked())
	assert.False(t, win.Input().PointerLocked())
}

func TestAWindowWithoutABackendLocksForATest(t *testing.T) {
	win := platform.NewWindow()

	win.LockPointer()

	assert.True(t, win.PointerLocked())
}

func TestAnUnfocusedWindowDoesNotLock(t *testing.T) {
	win := platform.NewWindow()
	win.SetFocused(false)

	win.LockPointer()

	assert.False(t, win.PointerLocked(), "the user is elsewhere")
}

func TestLosingTheFocusGivesThePointerBack(t *testing.T) {
	win := platform.NewWindow()
	backend := &locker{}
	win.Attach(backend)
	win.LockPointer()

	win.Sync(win.Size(), win.FramebufferSize(), false)

	assert.False(t, win.PointerLocked())
	assert.False(t, backend.locked)
	assert.True(t, win.TakePointerLost())
	assert.False(t, win.TakePointerLost(), "said once")
}

func TestATestLosingTheFocusGivesItBackToo(t *testing.T) {
	win := platform.NewWindow()
	win.LockPointer()

	win.SetFocused(false)

	assert.False(t, win.PointerLocked())
	assert.True(t, win.TakePointerLost())
	assert.Equal(t, geom.Vec2{}, win.Input().MouseDelta())
}
