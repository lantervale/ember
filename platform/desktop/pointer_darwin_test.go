//go:build darwin

package desktop //nolint:testpackage // tests the unexported native's guards on a locked pointer

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/inputfeed"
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

func TestOnlyTheActiveWindowHasThePointer(t *testing.T) {
	withHiddenWindow(t, func(h *glfw.Window) {
		win := platform.NewWindow()
		size := geom.V2(200, 100)
		win.Sync(size, size, true)
		n := &native{
			window: win,
			h:      h,
		}
		in := win.Input()

		n.pointerFocus(false)
		inputfeed.Of(in).BeginFrame()
		assert.False(t, in.PointerInside(), "behind another app")

		n.pointerFocus(true)
		inputfeed.Of(in).BeginFrame()
		x, y := h.GetCursorPos()
		at := geom.V2(float32(x), float32(y))
		assert.InDelta(t, 0, at.Dist(in.Mouse()), 5, "active again, the pointer is where it is, with no move")

		in.SetMouse(geom.V2(-9000, -9000))
		placeWheel(h, win)
		inputfeed.Of(in).BeginFrame()
		assert.False(t, in.PointerInside(), "this window is hidden, so another is active")
		assert.InDelta(t, 0, at.Dist(in.Mouse()), 5, "the wheel turns where the pointer is")
	})
}

// withHiddenWindow runs test on the main thread with a hidden window.
func withHiddenWindow(t *testing.T, test func(h *glfw.Window)) {
	t.Helper()
	woken(t)
	var failed error
	main(func() {
		h, err := hiddenWindow()
		if err != nil {
			failed = err
			return
		}
		defer h.Destroy()
		test(h)
	})
	if failed != nil {
		t.Skipf("no window here: %v", failed)
	}
}

func hiddenWindow() (*glfw.Window, error) {
	if err := glfw.Init(); err != nil {
		return nil, err
	}
	glfw.WindowHint(glfw.Visible, glfw.False)
	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)

	return glfw.CreateWindow(200, 100, "pointer", nil, nil)
}
