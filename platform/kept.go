package platform

// drawn is what drew into a window this frame: how many drawers, how
// many of them drew what they drew the frame before, and whether
// anything drew afresh.
type drawn struct {
	drawers, kept int
	fresh         bool
}

// BeginDrawing opens a frame's drawing into the window, forgetting the
// frame before's. The World calls it as each frame begins.
func (w *Window) BeginDrawing() { w.drawn = drawn{} }

// Drawing counts a drawer about to draw into the window, which then
// says with DrewKept whether it drew what it drew the frame before.
func (w *Window) Drawing() { w.drawn.drawers++ }

// DrewKept tells that a drawer drew what it drew the frame before, whole:
// a Document that replayed its last recording.
func (w *Window) DrewKept() { w.drawn.kept++ }

// DrewNew tells that something drew afresh into the window: a sprite, a
// light, a camera's view.
func (w *Window) DrewNew() { w.drawn.fresh = true }

// FrameKept reports whether the window shows this frame what it showed
// the frame before: drawers drew into it, every one kept its drawing and
// nothing drew afresh. A loop on demand then uploads and presents nothing
// for it.
func (w *Window) FrameKept() bool {
	d := w.drawn

	return d.drawers > 0 && d.kept == d.drawers && !d.fresh
}

// HasCapture reports whether a capture of the next frame drawn is asked
// for.
func (w *Window) HasCapture() bool { return w.capture != "" }
