package ios

/*
#include <stdlib.h>
#include "view_ios.h"
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
)

// screen is the primary window's backend: the app's one view. An app has no window to
// move, resize or decorate, and no cursor, so those do nothing.
type screen struct{ in *input.State }

func (screen) Clipboard() string {
	text := C.ember_clipboard()
	if text == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(text))

	return C.GoString(text)
}

func (screen) SetClipboard(text string) {
	held := C.CString(text)
	defer C.free(unsafe.Pointer(held))

	C.ember_set_clipboard(held)
}

// Wake has a frame asked for on another goroutine run: UIKit hears of it on its own.
func (screen) Wake() { C.ember_wake() }

func (s screen) ScreenCursor() (float64, float64) {
	at := s.in.Mouse()

	return float64(at.X), float64(at.Y)
}

func (screen) WindowPosition() (int, int)   { return 0, 0 }
func (screen) SetTitle(string)              {}
func (screen) SetCursor(platform.Cursor)    {}
func (screen) SetPosition(_, _ int)         {}
func (screen) SetSize(_, _ int)             {}
func (screen) SetResizable(bool)            {}
func (screen) SetAlwaysOnTop(bool)          {}
func (screen) SetSizeLimits(_, _ geom.Vec2) {}
func (screen) SetAspectRatio(_, _ int)      {}
func (screen) Maximize()                    {}
func (screen) Minimize()                    {}
func (screen) Restore()                     {}
func (screen) Raise()                       {}
func (screen) SetFullscreen(bool)           {}
func (screen) SetIcon([]image.Image)        {}
func (screen) StartDrag()                   {}
func (screen) DoubleClickTitleBar()         {}

var (
	_ platform.Backend = screen{}
	_ platform.Waker   = screen{}
)
