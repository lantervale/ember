//go:build darwin

package desktop

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/platform"
)

// LockPointer hides the pointer and holds it in the window through GLFW's
// disabled cursor, whose position goes on past every edge; off, it shows
// the pointer again where it was, in the cursor the window shows. A
// capture or a hidden run never takes the user's mouse.
func (n *native) LockPointer(on bool) {
	if n.scripted {
		return
	}
	if on {
		n.h.SetInputMode(glfw.CursorMode, glfw.CursorDisabled)
	} else {
		n.h.SetInputMode(glfw.CursorMode, glfw.CursorNormal)
		n.showCursor(n.window.Cursor())
	}
	x, y := n.h.GetCursorPos()
	placePointer(n.window, x, y)
}

// pointerFocus follows the window becoming the active one, or no more: macOS tells of the
// pointer in the active window alone, so in another it is out of the window (decision
// 0312), and back where it is as soon as the window is active again.
func (n *native) pointerFocus(active bool) {
	if n.scripted {
		return
	}
	if !active {
		n.window.Input().SetPointerInside(false)
		return
	}

	x, y := n.h.GetCursorPos()
	placePointer(n.window, x, y)
}

// placeWheel puts the pointer of a window behind where the wheel turns: macOS sends it the
// wheel, and no move, so its last place is not where the person scrolls.
func placeWheel(h *glfw.Window, win *platform.Window) {
	if h.GetAttrib(glfw.Focused) == glfw.True {
		return
	}

	x, y := h.GetCursorPos()
	placePointer(win, x, y)
	win.Input().SetPointerInside(false)
}
