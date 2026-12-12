//go:build darwin

package desktop

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/geom"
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
	at := geom.V2(float32(x), float32(y))
	n.window.Input().SetMouse(at)
}
