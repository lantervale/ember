//go:build !darwin

package desktop

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/platform"
)

// Only macOS locks the pointer for now: elsewhere a window is no
// platform.PointerLocker, so the pointer stays free when a program asks to
// lock it.

// pointerFocus does nothing: these systems tell of the pointer in every window.
func (n *native) pointerFocus(bool) {}

// placeWheel does nothing, for the same reason.
func placeWheel(*glfw.Window, *platform.Window) {}
